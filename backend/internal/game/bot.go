package game

import (
	"math/rand"
	"sort"
)

type botCardRef struct {
	card   Card
	source string // "BOARD" or "RESERVED"
	tier   int
	slot   int
}

// ExecuteBotTurn memeriksa apakah giliran saat ini milik bot dan mengeksekusi 1 aksi legal.
// Mengembalikan (true, nil) jika bot berhasil mengambil aksi.
func (r *Room) ExecuteBotTurn() (bool, error) {
	r.Mu.RLock()
	if r.Phase != PhasePlaying && r.Phase != PhaseFinalRound && r.Phase != PhaseDiscardExcess {
		r.Mu.RUnlock()
		return false, nil
	}
	if len(r.Players) == 0 || r.TurnIndex < 0 || r.TurnIndex >= len(r.Players) {
		r.Mu.RUnlock()
		return false, nil
	}
	bot := r.Players[r.TurnIndex]
	if !bot.IsBot {
		r.Mu.RUnlock()
		return false, nil
	}
	token := bot.SessionToken
	phase := r.Phase
	diff := normalizeBotDifficulty(string(bot.BotDifficulty))
	r.Mu.RUnlock()

	if phase == PhaseDiscardExcess {
		tokensToDiscard := r.chooseBotDiscard(token, diff)
		if len(tokensToDiscard) == 0 {
			return false, nil
		}
		if err := r.DiscardTokens(token, tokensToDiscard); err != nil {
			return false, err
		}
		return true, nil
	}

	// Evaluasi semua kandidat aksi di bawah RLock, lalu eksekusi lewat method Room normal.
	r.Mu.RLock()
	if r.TurnIndex < 0 || r.TurnIndex >= len(r.Players) || r.Players[r.TurnIndex].SessionToken != token {
		r.Mu.RUnlock()
		return false, nil
	}
	p := r.Players[r.TurnIndex]
	buyCandidate, reserveCandidate, takeTokens := r.planBotMoveLocked(p, diff)
	r.Mu.RUnlock()

	if buyCandidate != nil {
		if err := r.BuyCard(token, buyCandidate.source, buyCandidate.tier, buyCandidate.slot); err == nil {
			return true, nil
		}
	}

	if reserveCandidate != nil {
		if err := r.ReserveCard(token, reserveCandidate.source, reserveCandidate.tier, reserveCandidate.slot); err == nil {
			return true, nil
		}
	}

	if len(takeTokens) > 0 {
		if err := r.TakeTokens(token, takeTokens); err == nil {
			return true, nil
		}
	}

	// Fallback: coba reserve kartu papan atau deck jika bank kosong
	r.Mu.RLock()
	fallbackReserve := r.findAnyReserveLocked(r.Players[r.TurnIndex])
	r.Mu.RUnlock()
	if fallbackReserve != nil {
		if err := r.ReserveCard(token, fallbackReserve.source, fallbackReserve.tier, fallbackReserve.slot); err == nil {
			return true, nil
		}
	}

	return false, nil
}

func (r *Room) collectCandidateCardsLocked(p *Player) []botCardRef {
	refs := make([]botCardRef, 0, 15)
	boards := [][]*Card{r.BoardTier1, r.BoardTier2, r.BoardTier3}
	for tierIdx, board := range boards {
		for slotIdx, c := range board {
			if c != nil {
				refs = append(refs, botCardRef{
					card:   *c,
					source: "BOARD",
					tier:   tierIdx + 1,
					slot:   slotIdx,
				})
			}
		}
	}
	for slotIdx, c := range p.Reserved {
		refs = append(refs, botCardRef{
			card:   c,
			source: "RESERVED",
			tier:   c.Tier,
			slot:   slotIdx,
		})
	}
	return refs
}

func (r *Room) nobleNeedWeightLocked(p *Player, discount GemColor) float64 {
	best := 0.0
	for _, n := range r.Nobles {
		req := n.Requirements[discount]
		if req <= p.Bonuses[discount] {
			continue
		}
		totalRemaining := 0
		for _, g := range StandardGems {
			if n.Requirements[g] > p.Bonuses[g] {
				totalRemaining += n.Requirements[g] - p.Bonuses[g]
			}
		}
		weight := 18.0 / float64(totalRemaining+1)
		if totalRemaining == 1 {
			weight = 40.0
		}
		if weight > best {
			best = weight
		}
	}
	return best
}

func (r *Room) discountDemandLocked(p *Player, color GemColor) float64 {
	demand := 0.0
	for _, board := range [][]*Card{r.BoardTier2, r.BoardTier3} {
		for _, c := range board {
			if c != nil && c.Cost[color] > p.Bonuses[color] {
				demand += 1.5
			}
		}
	}
	for _, c := range p.Reserved {
		if c.Cost[color] > p.Bonuses[color] {
			demand += 2.5
		}
	}
	return demand
}

func (r *Room) scoreBuyLocked(p *Player, ref botCardRef, diff BotDifficulty) float64 {
	payment, ok := CalculatePayment(p, ref.card)
	if !ok {
		return -1
	}

	score := float64(ref.card.Points) * 14.0
	if p.Score+ref.card.Points >= r.TargetPoints {
		score += 500.0
	}

	nobleBonus := r.nobleNeedWeightLocked(p, ref.card.Discount)
	demandBonus := r.discountDemandLocked(p, ref.card.Discount)

	// Saat mendekati target poin, utamakan poin murni daripada diskon jangka panjang
	if p.Score >= r.TargetPoints-5 || r.Phase == PhaseFinalRound {
		score += float64(ref.card.Points)*8.0 + nobleBonus*1.2 + demandBonus*0.4
	} else {
		score += nobleBonus + demandBonus*2.2 + 5.0
	}

	if ref.source == "RESERVED" {
		score += 4.0 // Kosongkan slot reserve
	}

	spentTotal := payment.Total()
	score -= float64(spentTotal) * 0.6
	score -= float64(payment[Gold]) * 1.2

	if diff == BotEasy {
		score += rand.Float64()*12.0 - 6.0
	}
	return score
}

func (r *Room) cardDeficitLocked(p *Player, card Card) (GemSet, int) {
	deficit := NewGemSet()
	total := 0
	for _, g := range StandardGems {
		need := card.Cost[g] - p.Bonuses[g] - p.Tokens[g]
		if need > 0 {
			deficit[g] = need
			total += need
		}
	}
	return deficit, total
}

func (r *Room) pickBestTargetsLocked(p *Player, diff BotDifficulty) ([]botCardRef, GemSet) {
	candidates := r.collectCandidateCardsLocked(p)
	type scoredTarget struct {
		ref     botCardRef
		score   float64
		deficit GemSet
	}

	scored := make([]scoredTarget, 0, len(candidates))
	for _, ref := range candidates {
		if _, ok := CalculatePayment(p, ref.card); ok {
			continue
		}
		def, totalDef := r.cardDeficitLocked(p, ref.card)
		if totalDef <= 0 {
			continue
		}

		val := float64(ref.card.Points)*12.0 + r.nobleNeedWeightLocked(p, ref.card.Discount) + r.discountDemandLocked(p, ref.card.Discount)*1.5 + 4.0
		if p.Score+ref.card.Points >= r.TargetPoints {
			val += 60.0
		}
		if ref.source == "RESERVED" {
			val += 10.0
		}
		if diff == BotEasy {
			val += rand.Float64()*8.0 - 4.0
		}

		// Penalti jika deficit jauh lebih besar dari sisa kapasitas chip
		desirability := val / float64(totalDef+2)
		scored = append(scored, scoredTarget{
			ref:     ref,
			score:   desirability,
			deficit: def,
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	priorities := NewGemSet()
	topRefs := make([]botCardRef, 0, 3)
	limit := 3
	if len(scored) < limit {
		limit = len(scored)
	}
	for i := 0; i < limit; i++ {
		topRefs = append(topRefs, scored[i].ref)
		weight := 4 - i
		for _, g := range StandardGems {
			priorities[g] += scored[i].deficit[g] * weight
		}
	}
	return topRefs, priorities
}

func (r *Room) planBotMoveLocked(p *Player, diff BotDifficulty) (buy *botCardRef, reserve *botCardRef, take []GemColor) {
	candidates := r.collectCandidateCardsLocked(p)

	var bestBuy *botCardRef
	bestBuyScore := -1.0
	for i := range candidates {
		s := r.scoreBuyLocked(p, candidates[i], diff)
		if s > bestBuyScore {
			bestBuyScore = s
			refCopy := candidates[i]
			bestBuy = &refCopy
		}
	}

	// Pada Easy, sesekali (20%) tetap ambil token jika kartu yang bisa dibeli bernilai 0 poin
	if bestBuy != nil && !(diff == BotEasy && bestBuy.card.Points == 0 && rand.Intn(5) == 0) {
		return bestBuy, nil, nil
	}

	topTargets, colorPriority := r.pickBestTargetsLocked(p, diff)

	// Hard/Normal mempertimbangkan Reserve kartu bernilai tinggi jika chip hampir penuh atau kartu sangat dekat
	if diff != BotEasy && len(p.Reserved) < 3 && len(topTargets) > 0 {
		for _, t := range topTargets {
			if t.source != "BOARD" {
				continue
			}
			_, def := r.cardDeficitLocked(p, t.card)
			shouldReserve := false
			if diff == BotHard && t.card.Points >= 2 && def <= 3 && (r.Bank[Gold] > 0 || p.Tokens.Total() >= 8) {
				shouldReserve = true
			} else if p.Tokens.Total() >= 9 && def <= 4 {
				shouldReserve = true
			}
			if shouldReserve {
				refCopy := t
				return nil, &refCopy, nil
			}
		}
	}

	// Coba ambil 2 token sama jika warna prioritas tinggi butuh >= 2 dan stok bank >= 4
	if diff != BotEasy {
		var bestDouble GemColor
		bestDoubleNeed := 0
		for _, g := range StandardGems {
			if r.Bank[g] >= 4 && colorPriority[g] > bestDoubleNeed {
				// Pastikan warna lain memang tidak lebih mendesak untuk 3 warna berbeda
				if len(topTargets) > 0 {
					def, _ := r.cardDeficitLocked(p, topTargets[0].card)
					if def[g] >= 2 {
						bestDoubleNeed = colorPriority[g]
						bestDouble = g
					}
				}
			}
		}
		if bestDouble != "" && p.Tokens.Total() <= 8 {
			return nil, nil, []GemColor{bestDouble, bestDouble}
		}
	}

	// Ambil hingga 3 warna berbeda sesuai prioritas kebutuhan
	avail := make([]GemColor, 0, len(StandardGems))
	for _, g := range StandardGems {
		if r.Bank[g] > 0 {
			avail = append(avail, g)
		}
	}
	if len(avail) > 0 {
		sort.Slice(avail, func(i, j int) bool {
			pi, pj := colorPriority[avail[i]], colorPriority[avail[j]]
			if pi == pj {
				return r.Bank[avail[i]] > r.Bank[avail[j]]
			}
			return pi > pj
		})
		count := 3
		if len(avail) < count {
			count = len(avail)
		}
		return nil, nil, avail[:count]
	}

	// Jika bank token standar habis total, coba reserve
	if len(p.Reserved) < 3 {
		return nil, r.findAnyReserveLocked(p), nil
	}
	return nil, nil, nil
}

func (r *Room) findAnyReserveLocked(p *Player) *botCardRef {
	if len(p.Reserved) >= 3 {
		return nil
	}
	boards := [][]*Card{r.BoardTier3, r.BoardTier2, r.BoardTier1}
	tiers := []int{3, 2, 1}
	for idx, board := range boards {
		for slot, c := range board {
			if c != nil {
				return &botCardRef{source: "BOARD", tier: tiers[idx], slot: slot}
			}
		}
	}
	decks := [][]Card{r.DeckTier3, r.DeckTier2, r.DeckTier1}
	for idx, d := range decks {
		if len(d) > 0 {
			return &botCardRef{source: "DECK", tier: tiers[idx], slot: 0}
		}
	}
	return nil
}

func (r *Room) chooseBotDiscard(sessionToken string, diff BotDifficulty) []GemColor {
	r.Mu.RLock()
	defer r.Mu.RUnlock()

	if len(r.Players) == 0 || r.TurnIndex < 0 || r.TurnIndex >= len(r.Players) {
		return nil
	}
	p := r.Players[r.TurnIndex]
	if p.SessionToken != sessionToken {
		return nil
	}

	excess := p.Tokens.Total() - 10
	if excess <= 0 {
		return nil
	}

	_, priority := r.pickBestTargetsLocked(p, diff)
	// Bangun pool semua token milik bot dengan bobot "layak dibuang"
	type tokenChoice struct {
		color GemColor
		keep  int
	}
	pool := make([]tokenChoice, 0, p.Tokens.Total())
	for _, g := range AllGems {
		cnt := p.Tokens[g]
		keepScore := priority[g]
		if g == Gold {
			keepScore = 10000 // Hindari membuang Gold sebisa mungkin
		}
		for i := 0; i < cnt; i++ {
			pool = append(pool, tokenChoice{color: g, keep: keepScore})
		}
	}

	sort.Slice(pool, func(i, j int) bool {
		return pool[i].keep < pool[j].keep
	})

	out := make([]GemColor, 0, excess)
	for i := 0; i < excess && i < len(pool); i++ {
		out = append(out, pool[i].color)
	}
	return out
}
