package game

import "fmt"

// CalculatePayment menghitung token yang harus dibayar pemain untuk membeli kartu,
// termasuk pemakaian token Gold sebagai wildcard jika token warna kurang.
func CalculatePayment(player *Player, card Card) (GemSet, bool) {
	payment := NewGemSet()
	goldNeeded := 0

	for _, color := range StandardGems {
		cost := card.Cost[color]
		if cost <= 0 {
			continue
		}
		discounted := cost - player.Bonuses[color]
		if discounted <= 0 {
			continue
		}

		avail := player.Tokens[color]
		if avail >= discounted {
			payment[color] = discounted
		} else {
			payment[color] = avail
			goldNeeded += discounted - avail
		}
	}

	if goldNeeded > player.Tokens[Gold] {
		return nil, false
	}
	payment[Gold] = goldNeeded
	return payment, true
}

// CheckAndAwardNoble memeriksa apakah pemain memenuhi syarat salah satu bangsawan di papan.
// Maksimal 1 bangsawan per giliran sesuai aturan Splendor.
func CheckAndAwardNoble(r *Room, player *Player) *Noble {
	for i, noble := range r.Nobles {
		eligible := true
		for _, color := range StandardGems {
			if player.Bonuses[color] < noble.Requirements[color] {
				eligible = false
				break
			}
		}
		if eligible {
			awarded := noble
			r.Nobles = append(r.Nobles[:i], r.Nobles[i+1:]...)
			player.Nobles = append(player.Nobles, awarded)
			player.Score += awarded.Points
			r.AddLog(fmt.Sprintf("%s dikunjungi bangsawan %s (+%d poin)", player.Username, awarded.Name, awarded.Points))
			return &awarded
		}
	}
	return nil
}

// DetermineWinner menentukan pemenang berdasarkan skor tertinggi, lalu jumlah kartu paling sedikit.
func DetermineWinner(players []*Player) string {
	if len(players) == 0 {
		return ""
	}
	best := players[0]
	for _, p := range players[1:] {
		if p.Score > best.Score {
			best = p
		} else if p.Score == best.Score && p.CardCount < best.CardCount {
			best = p
		}
	}
	return best.ID
}

// GemNameID mengembalikan nama warna permata dalam bahasa Indonesia untuk action log.
func GemNameID(c GemColor) string {
	switch c {
	case Diamond:
		return "Berlian"
	case Sapphire:
		return "Safir"
	case Emerald:
		return "Zamrud"
	case Ruby:
		return "Rubi"
	case Onyx:
		return "Oniks"
	case Gold:
		return "Emas"
	default:
		return string(c)
	}
}
