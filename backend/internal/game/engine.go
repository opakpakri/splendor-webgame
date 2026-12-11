package game

import (
	"fmt"
	"strings"
	"time"
)

func (r *Room) validateTurn(sessionToken string) (*Player, error) {
	if r.Phase != PhasePlaying && r.Phase != PhaseFinalRound {
		return nil, fmt.Errorf("bukan fase bermain aktif")
	}
	if len(r.Players) == 0 {
		return nil, fmt.Errorf("tidak ada pemain")
	}
	current := r.Players[r.TurnIndex]
	if current.SessionToken != sessionToken {
		return nil, fmt.Errorf("bukan giliran Anda")
	}
	return current, nil
}

func (r *Room) getBoardAndDeck(tier int) ([]*Card, *[]Card, error) {
	switch tier {
	case 1:
		return r.BoardTier1, &r.DeckTier1, nil
	case 2:
		return r.BoardTier2, &r.DeckTier2, nil
	case 3:
		return r.BoardTier3, &r.DeckTier3, nil
	default:
		return nil, nil, fmt.Errorf("tier tidak valid: %d", tier)
	}
}

func (r *Room) endTurnCheck(player *Player) {
	if player.Tokens.Total() > 10 {
		r.WasFinalRound = (r.Phase == PhaseFinalRound)
		r.Phase = PhaseDiscardExcess
		r.AddLog(fmt.Sprintf("%s memiliki %d token (>10), harus membuang kelebihan", player.Username, player.Tokens.Total()))
		return
	}
	r.completeTurn(player)
}

func (r *Room) completeTurn(player *Player) {
	now := time.Now().Unix()
	if r.TurnStartedAt > 0 && now >= r.TurnStartedAt {
		player.PlayTimeSec += now - r.TurnStartedAt
	}
	r.TurnStartedAt = now

	CheckAndAwardNoble(r, player)

	target := r.TargetPoints
	if target <= 0 {
		target = 15
	}

	if player.Score >= target && r.Phase == PhasePlaying {
		r.Phase = PhaseFinalRound
		r.AddLog(fmt.Sprintf("%s mencapai %d poin (target %d)! Ronde terakhir dimulai.", player.Username, player.Score, target))
	} else if r.WasFinalRound && r.Phase == PhaseDiscardExcess {
		r.Phase = PhaseFinalRound
	} else if r.Phase == PhaseDiscardExcess {
		if player.Score >= target {
			r.Phase = PhaseFinalRound
			r.AddLog(fmt.Sprintf("%s mencapai %d poin (target %d)! Ronde terakhir dimulai.", player.Username, player.Score, target))
		} else {
			r.Phase = PhasePlaying
		}
	}
	r.WasFinalRound = false

	r.TurnIndex = (r.TurnIndex + 1) % len(r.Players)
	if r.Phase == PhaseFinalRound && r.TurnIndex == 0 {
		r.Phase = PhaseFinished
		r.FinishedAt = now
		r.WinnerID = DetermineWinner(r.Players)
		for _, p := range r.Players {
			if p.ID == r.WinnerID {
				r.AddLog(fmt.Sprintf("Permainan selesai! Pemenang: %s (%d poin)", p.Username, p.Score))
				break
			}
		}
	} else if r.TurnIndex == 0 {
		r.Round++
	}
}

// SkipTimedOutTurn men-skip giliran pemain saat ini jika waktu giliran telah melewati TurnTimeLimitSec.
// Parameter expectedTurnStartedAt dan expectedTurnIndex memastikan tidak salah men-skip giliran yang baru saja berpindah.
func (r *Room) SkipTimedOutTurn(expectedTurnStartedAt int64, expectedTurnIndex int) (bool, error) {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	if r.TurnTimeLimitSec <= 0 {
		return false, nil
	}
	if r.Phase != PhasePlaying && r.Phase != PhaseFinalRound && r.Phase != PhaseDiscardExcess {
		return false, nil
	}
	if len(r.Players) == 0 || r.TurnIndex < 0 || r.TurnIndex >= len(r.Players) {
		return false, nil
	}
	if r.TurnIndex != expectedTurnIndex || r.TurnStartedAt != expectedTurnStartedAt || r.TurnStartedAt <= 0 {
		return false, nil
	}

	now := time.Now().Unix()
	if now-r.TurnStartedAt < int64(r.TurnTimeLimitSec) {
		return false, nil
	}

	player := r.Players[r.TurnIndex]
	r.LastUpdatedAt = now

	// Jika waktu habis saat sedang fase buang kelebihan token (>10), kembalikan kelebihan token ke bank otomatis.
	if r.Phase == PhaseDiscardExcess && player.Tokens.Total() > 10 {
		excess := player.Tokens.Total() - 10
		for excess > 0 {
			var maxColor GemColor
			maxCount := 0
			for _, g := range StandardGems {
				if player.Tokens[g] > maxCount {
					maxCount = player.Tokens[g]
					maxColor = g
				}
			}
			if maxCount == 0 && player.Tokens[Gold] > 0 {
				maxColor = Gold
				maxCount = player.Tokens[Gold]
			}
			if maxCount == 0 {
				break
			}
			player.Tokens[maxColor]--
			r.Bank[maxColor]++
			excess--
		}
	}

	r.AddLog(fmt.Sprintf("Waktu habis (%ds)! Giliran %s di-skip di ronde %d.", r.TurnTimeLimitSec, player.Username, r.Round))
	r.completeTurn(player)
	return true, nil
}

// TakeTokens memproses pengambilan 3 token warna berbeda atau 2 token warna sama.
func (r *Room) TakeTokens(sessionToken string, tokens []GemColor) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.LastUpdatedAt = time.Now().Unix()

	player, err := r.validateTurn(sessionToken)
	if err != nil {
		return err
	}

	n := len(tokens)
	if n == 0 || n > 3 {
		return fmt.Errorf("jumlah token harus 1 hingga 3")
	}

	for _, t := range tokens {
		if !IsStandardGem(t) {
			return fmt.Errorf("tidak dapat mengambil token %s secara langsung", t)
		}
	}

	if n == 2 && tokens[0] == tokens[1] {
		// Ambil 2 warna sama: stok bank minimal 4
		color := tokens[0]
		if r.Bank[color] < 4 {
			return fmt.Errorf("stok %s di bank kurang dari 4", GemNameID(color))
		}
		r.Bank[color] -= 2
		player.Tokens[color] += 2
		r.AddLog(fmt.Sprintf("%s mengambil 2 token %s", player.Username, GemNameID(color)))
	} else {
		// Ambil warna berbeda (normalnya 3, atau <3 jika warna tersedia di bank < 3)
		seen := make(map[GemColor]bool)
		for _, t := range tokens {
			if seen[t] {
				return fmt.Errorf("warna token harus berbeda jika bukan 2 warna sama")
			}
			seen[t] = true
			if r.Bank[t] < 1 {
				return fmt.Errorf("stok %s di bank habis", GemNameID(t))
			}
		}

		// Jika ambil kurang dari 3, pastikan memang warna tersedia di bank <= n
		if n < 3 {
			availableColors := 0
			for _, c := range StandardGems {
				if r.Bank[c] > 0 {
					availableColors++
				}
			}
			if availableColors > n {
				return fmt.Errorf("harus mengambil 3 warna berbeda jika tersedia di bank")
			}
		}

		names := make([]string, 0, n)
		for _, t := range tokens {
			r.Bank[t]--
			player.Tokens[t]++
			names = append(names, GemNameID(t))
		}
		r.AddLog(fmt.Sprintf("%s mengambil %d token: %s", player.Username, n, strings.Join(names, ", ")))
	}

	r.endTurnCheck(player)
	return nil
}

// ReserveCard menyimpan kartu dari papan atau dek tertutup ke tangan pemain.
func (r *Room) ReserveCard(sessionToken, source string, tier, slotIndex int) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.LastUpdatedAt = time.Now().Unix()

	player, err := r.validateTurn(sessionToken)
	if err != nil {
		return err
	}

	if len(player.Reserved) >= 3 {
		return fmt.Errorf("slot cadangan sudah penuh (maksimal 3)")
	}

	board, deck, err := r.getBoardAndDeck(tier)
	if err != nil {
		return err
	}

	var reservedCard Card
	switch source {
	case "BOARD":
		if slotIndex < 0 || slotIndex >= 4 || board[slotIndex] == nil {
			return fmt.Errorf("slot kartu di papan kosong atau tidak valid")
		}
		reservedCard = *board[slotIndex]
		if len(*deck) > 0 {
			next := (*deck)[0]
			*deck = (*deck)[1:]
			board[slotIndex] = &next
		} else {
			board[slotIndex] = nil
		}
		r.AddLog(fmt.Sprintf("%s mencadangkan kartu Tier %d dari papan", player.Username, tier))
	case "DECK":
		if len(*deck) == 0 {
			return fmt.Errorf("dek Tier %d sudah habis", tier)
		}
		reservedCard = (*deck)[0]
		*deck = (*deck)[1:]
		r.AddLog(fmt.Sprintf("%s mencadangkan kartu tertutup dari dek Tier %d", player.Username, tier))
	default:
		return fmt.Errorf("source reserve tidak valid: %s", source)
	}

	player.Reserved = append(player.Reserved, reservedCard)
	player.ReservedCnt = len(player.Reserved)

	if r.Bank[Gold] > 0 {
		r.Bank[Gold]--
		player.Tokens[Gold]++
	}

	r.endTurnCheck(player)
	return nil
}

// BuyCard membeli kartu dari papan atau dari kartu cadangan pemain.
func (r *Room) BuyCard(sessionToken, source string, tier, slotIndex int) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.LastUpdatedAt = time.Now().Unix()

	player, err := r.validateTurn(sessionToken)
	if err != nil {
		return err
	}

	var targetCard Card
	switch source {
	case "BOARD":
		board, _, err := r.getBoardAndDeck(tier)
		if err != nil {
			return err
		}
		if slotIndex < 0 || slotIndex >= 4 || board[slotIndex] == nil {
			return fmt.Errorf("slot kartu di papan kosong atau tidak valid")
		}
		targetCard = *board[slotIndex]
	case "RESERVED":
		if slotIndex < 0 || slotIndex >= len(player.Reserved) {
			return fmt.Errorf("slot kartu cadangan tidak valid")
		}
		targetCard = player.Reserved[slotIndex]
	default:
		return fmt.Errorf("source pembelian tidak valid: %s", source)
	}

	payment, ok := CalculatePayment(player, targetCard)
	if !ok {
		return fmt.Errorf("token dan diskon tidak mencukupi")
	}

	// Potong token pemain dan kembalikan ke bank
	for _, color := range AllGems {
		if payment[color] > 0 {
			player.Tokens[color] -= payment[color]
			r.Bank[color] += payment[color]
		}
	}

	// Hapus kartu dari sumbernya
	if source == "BOARD" {
		board, deck, _ := r.getBoardAndDeck(tier)
		if len(*deck) > 0 {
			next := (*deck)[0]
			*deck = (*deck)[1:]
			board[slotIndex] = &next
		} else {
			board[slotIndex] = nil
		}
	} else {
		player.Reserved = append(player.Reserved[:slotIndex], player.Reserved[slotIndex+1:]...)
		player.ReservedCnt = len(player.Reserved)
	}

	// Tambahkan bonus & skor ke pemain
	player.Score += targetCard.Points
	player.Bonuses[targetCard.Discount]++
	player.CardCount++

	r.AddLog(fmt.Sprintf("%s membeli kartu Tier %d (%s, +%d poin)", player.Username, targetCard.Tier, GemNameID(targetCard.Discount), targetCard.Points))

	r.endTurnCheck(player)
	return nil
}

// DiscardTokens membuang kelebihan token saat fase DISCARD_EXCESS.
func (r *Room) DiscardTokens(sessionToken string, tokens []GemColor) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.LastUpdatedAt = time.Now().Unix()

	if r.Phase != PhaseDiscardExcess {
		return fmt.Errorf("tidak sedang dalam fase pembuangan token")
	}
	player := r.Players[r.TurnIndex]
	if player.SessionToken != sessionToken {
		return fmt.Errorf("bukan giliran Anda")
	}

	total := player.Tokens.Total()
	needed := total - 10
	if len(tokens) != needed {
		return fmt.Errorf("harus membuang tepat %d token", needed)
	}

	// Simulasikan pengurangan agar tidak negatif
	counts := make(map[GemColor]int)
	for _, t := range tokens {
		counts[t]++
	}
	for c, cnt := range counts {
		if player.Tokens[c] < cnt {
			return fmt.Errorf("jumlah token %s tidak mencukupi untuk dibuang", GemNameID(c))
		}
	}

	names := make([]string, 0, len(tokens))
	for _, t := range tokens {
		player.Tokens[t]--
		r.Bank[t]++
		names = append(names, GemNameID(t))
	}
	r.AddLog(fmt.Sprintf("%s membuang %d token: %s", player.Username, len(tokens), strings.Join(names, ", ")))

	r.completeTurn(player)
	return nil
}

// VoteTerminate memproses voting untuk mengakhiri permainan lebih awal.
const (
	terminateVoteDurationSec = 8
	terminateVoteCooldownSec = 60
)

// VoteTerminate memproses voting untuk mengakhiri permainan lebih awal.
// Durasi voting 8 detik dan memiliki cooldown 60 detik setelah voting gagal/dibatalkan.
// Jika semua pemain setuju, permainan langsung selesai dan pemenang/peringkat dihitung.
func (r *Room) VoteTerminate(sessionToken string, agree bool) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	now := time.Now().Unix()
	r.LastUpdatedAt = now

	if r.Phase != PhasePlaying && r.Phase != PhaseFinalRound && r.Phase != PhaseDiscardExcess {
		return fmt.Errorf("voting hanya dapat dilakukan saat permainan berlangsung")
	}

	var sender *Player
	for _, p := range r.Players {
		if p.SessionToken == sessionToken {
			sender = p
			break
		}
	}
	if sender == nil {
		return fmt.Errorf("pemain tidak ditemukan")
	}

	if !agree {
		if len(r.TerminateVotes) > 0 {
			if r.TerminateVoteCooldowns == nil {
				r.TerminateVoteCooldowns = make(map[string]int64)
			}
			if r.TerminateVoteInitiatorID != "" {
				r.TerminateVoteCooldowns[r.TerminateVoteInitiatorID] = now + terminateVoteCooldownSec
			}
			r.TerminateVotes = make([]string, 0)
			r.TerminateVoteExpiresAt = 0
			r.TerminateVoteInitiatorID = ""
			r.AddLog(fmt.Sprintf("%s menolak mengakhiri permainan. Voting dibatalkan.", sender.Username))
		}
		return nil
	}

	// Cek apakah voting yang sedang berjalan sudah habis waktunya
	if len(r.TerminateVotes) > 0 && r.TerminateVoteExpiresAt > 0 && now >= r.TerminateVoteExpiresAt {
		if r.TerminateVoteCooldowns == nil {
			r.TerminateVoteCooldowns = make(map[string]int64)
		}
		if r.TerminateVoteInitiatorID != "" {
			r.TerminateVoteCooldowns[r.TerminateVoteInitiatorID] = now + terminateVoteCooldownSec
		}
		r.TerminateVotes = make([]string, 0)
		r.TerminateVoteExpiresAt = 0
		r.TerminateVoteInitiatorID = ""
		r.AddLog("Waktu voting akhiri permainan habis (8 detik). Voting dibatalkan.")
		return fmt.Errorf("waktu voting habis")
	}

	// Jika memulai voting baru, cek cooldown 1 menit khusus untuk pemain yang memulai
	if len(r.TerminateVotes) == 0 {
		if until, ok := r.TerminateVoteCooldowns[sender.ID]; ok && until > now {
			remaining := until - now
			return fmt.Errorf("voting Anda sedang cooldown, tunggu %d detik", remaining)
		}
		r.TerminateVoteInitiatorID = sender.ID
		r.TerminateVoteExpiresAt = now + terminateVoteDurationSec
	}

	for _, id := range r.TerminateVotes {
		if id == sender.ID {
			return nil
		}
	}
	r.TerminateVotes = append(r.TerminateVotes, sender.ID)
	r.AddLog(fmt.Sprintf("%s setuju mengakhiri permainan (%d/%d)", sender.Username, len(r.TerminateVotes), len(r.Players)))

	// Bot otomatis menyetujui voting pengakhiran permainan dari pemain manusia
	if !sender.IsBot {
		for _, p := range r.Players {
			if !p.IsBot {
				continue
			}
			alreadyVoted := false
			for _, id := range r.TerminateVotes {
				if id == p.ID {
					alreadyVoted = true
					break
				}
			}
			if !alreadyVoted {
				r.TerminateVotes = append(r.TerminateVotes, p.ID)
			}
		}
	}

	if len(r.TerminateVotes) >= len(r.Players) {
		if len(r.Players) > 0 && r.TurnStartedAt > 0 && now >= r.TurnStartedAt {
			r.Players[r.TurnIndex].PlayTimeSec += now - r.TurnStartedAt
		}
		r.Phase = PhaseFinished
		r.FinishedAt = now
		r.WinnerID = DetermineWinner(r.Players)
		r.TerminateVotes = make([]string, 0)
		r.TerminateVoteExpiresAt = 0
		r.TerminateVoteInitiatorID = ""
		r.TerminateVoteCooldowns = make(map[string]int64)
		for _, p := range r.Players {
			if p.ID == r.WinnerID {
				r.AddLog(fmt.Sprintf("Permainan diakhiri bersama! Pemenang: %s (%d poin)", p.Username, p.Score))
				break
			}
		}
	}

	return nil
}

// ExpireTerminateVote membatalkan voting akhiri permainan jika melewati batas 8 detik dan memulai cooldown 60 detik untuk pemulai voting.
func (r *Room) ExpireTerminateVote(expectedExpiresAt int64) (bool, error) {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	if len(r.TerminateVotes) == 0 || r.TerminateVoteExpiresAt <= 0 || r.TerminateVoteExpiresAt != expectedExpiresAt {
		return false, nil
	}
	now := time.Now().Unix()
	if now < r.TerminateVoteExpiresAt {
		return false, nil
	}

	if r.TerminateVoteCooldowns == nil {
		r.TerminateVoteCooldowns = make(map[string]int64)
	}
	if r.TerminateVoteInitiatorID != "" {
		r.TerminateVoteCooldowns[r.TerminateVoteInitiatorID] = now + terminateVoteCooldownSec
	}
	r.TerminateVotes = make([]string, 0)
	r.TerminateVoteExpiresAt = 0
	r.TerminateVoteInitiatorID = ""
	r.LastUpdatedAt = now
	r.AddLog("Waktu voting akhiri permainan habis (8 detik). Voting dibatalkan.")
	return true, nil
}

// LeavePlayer menghapus pemain yang menekan tombol keluar secara eksplisit.
// Mengembalikan true jika tidak ada pemain manusia tersisa di dalam room.
func (r *Room) LeavePlayer(sessionToken string) bool {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	idx := -1
	for i, p := range r.Players {
		if p.SessionToken == sessionToken {
			idx = i
			break
		}
	}
	if idx == -1 {
		return false
	}

	leaving := r.Players[idx]
	r.Players = append(r.Players[:idx], r.Players[idx+1:]...)
	now := time.Now().Unix()
	r.LastUpdatedAt = now

	humanCount := 0
	for _, p := range r.Players {
		if !p.IsBot {
			humanCount++
		}
	}
	if humanCount == 0 {
		return true
	}

	if leaving.IsHost {
		for _, p := range r.Players {
			if !p.IsBot {
				p.IsHost = true
				r.AddLog(fmt.Sprintf("%s kini menjadi Host.", p.Username))
				break
			}
		}
	}

	if r.Phase == PhaseLobby {
		r.AddLog(fmt.Sprintf("%s keluar dari lobby", leaving.Username))
		return false
	}

	if r.Phase == PhaseFinished {
		return false
	}

	// Kembalikan token milik pemain yang keluar ke bank
	for _, g := range AllGems {
		if leaving.Tokens[g] > 0 {
			r.Bank[g] += leaving.Tokens[g]
			leaving.Tokens[g] = 0
		}
	}

	// Hapus dari TerminateVotes jika ada
	filteredVotes := make([]string, 0, len(r.TerminateVotes))
	for _, id := range r.TerminateVotes {
		if id != leaving.ID {
			filteredVotes = append(filteredVotes, id)
		}
	}
	r.TerminateVotes = filteredVotes

	r.AddLog(fmt.Sprintf("%s keluar dari permainan", leaving.Username))

	if len(r.Players) == 1 {
		r.Phase = PhaseFinished
		r.FinishedAt = now
		r.WinnerID = r.Players[0].ID
		r.AddLog(fmt.Sprintf("Permainan selesai! Pemenang: %s (%d poin)", r.Players[0].Username, r.Players[0].Score))
		return false
	}

	if idx < r.TurnIndex {
		r.TurnIndex--
	} else if idx == r.TurnIndex {
		if r.TurnIndex >= len(r.Players) {
			r.TurnIndex = 0
			if r.Phase == PhaseFinalRound || (r.Phase == PhaseDiscardExcess && r.WasFinalRound) {
				r.Phase = PhaseFinished
				r.FinishedAt = now
				r.WinnerID = DetermineWinner(r.Players)
				r.WasFinalRound = false
				for _, p := range r.Players {
					if p.ID == r.WinnerID {
						r.AddLog(fmt.Sprintf("Permainan selesai! Pemenang: %s (%d poin)", p.Username, p.Score))
						break
					}
				}
				return false
			}
			r.Round++
		}
		if r.Phase == PhaseDiscardExcess {
			if r.WasFinalRound {
				r.Phase = PhaseFinalRound
			} else {
				r.Phase = PhasePlaying
			}
			r.WasFinalRound = false
		}
		r.TurnStartedAt = now
	}

	return false
}

// SendChat menambahkan pesan obrolan dari pemain ke dalam room.
func (r *Room) SendChat(sessionToken, text string) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	clean := strings.TrimSpace(text)
	if clean == "" {
		return fmt.Errorf("pesan tidak boleh kosong")
	}
	if len(clean) > 200 {
		clean = clean[:200]
	}

	var sender *Player
	for _, p := range r.Players {
		if p.SessionToken == sessionToken {
			sender = p
			break
		}
	}
	if sender == nil {
		return fmt.Errorf("pemain tidak ditemukan")
	}

	r.Chats = append(r.Chats, ChatMessage{
		PlayerID: sender.ID,
		Username: sender.Username,
		Text:     clean,
		SentAt:   time.Now().Unix(),
	})
	if len(r.Chats) > 50 {
		r.Chats = r.Chats[len(r.Chats)-50:]
	}
	r.LastUpdatedAt = time.Now().Unix()
	return nil
}
