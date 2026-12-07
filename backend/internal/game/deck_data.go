package game

func card(id string, tier, points int, discount GemColor, d, s, e, r, o int) Card {
	cost := GemSet{}
	if d > 0 {
		cost[Diamond] = d
	}
	if s > 0 {
		cost[Sapphire] = s
	}
	if e > 0 {
		cost[Emerald] = e
	}
	if r > 0 {
		cost[Ruby] = r
	}
	if o > 0 {
		cost[Onyx] = o
	}
	return Card{
		ID:       id,
		Tier:     tier,
		Points:   points,
		Discount: discount,
		Cost:     cost,
	}
}

func noble(id, name string, d, s, e, r, o int) Noble {
	req := GemSet{}
	if d > 0 {
		req[Diamond] = d
	}
	if s > 0 {
		req[Sapphire] = s
	}
	if e > 0 {
		req[Emerald] = e
	}
	if r > 0 {
		req[Ruby] = r
	}
	if o > 0 {
		req[Onyx] = o
	}
	return Noble{
		ID:           id,
		Name:         name,
		Points:       3,
		Requirements: req,
	}
}

// GetAllTier1Cards mengembalikan 40 kartu Tier 1 resmi Splendor.
func GetAllTier1Cards() []Card {
	return []Card{
		// Onyx (8)
		card("t1_o1", 1, 0, Onyx, 1, 1, 1, 1, 0),
		card("t1_o2", 1, 0, Onyx, 1, 2, 1, 1, 0),
		card("t1_o3", 1, 0, Onyx, 2, 2, 0, 1, 0),
		card("t1_o4", 1, 0, Onyx, 0, 0, 1, 3, 1),
		card("t1_o5", 1, 0, Onyx, 0, 0, 2, 1, 0),
		card("t1_o6", 1, 0, Onyx, 2, 0, 2, 0, 0),
		card("t1_o7", 1, 0, Onyx, 0, 0, 3, 0, 0),
		card("t1_o8", 1, 1, Onyx, 0, 4, 0, 0, 0),

		// Diamond (8)
		card("t1_d1", 1, 0, Diamond, 0, 1, 1, 1, 1),
		card("t1_d2", 1, 0, Diamond, 0, 1, 2, 1, 1),
		card("t1_d3", 1, 0, Diamond, 0, 2, 2, 0, 1),
		card("t1_d4", 1, 0, Diamond, 3, 1, 0, 0, 1),
		card("t1_d5", 1, 0, Diamond, 0, 0, 0, 2, 1),
		card("t1_d6", 1, 0, Diamond, 0, 2, 0, 0, 2),
		card("t1_d7", 1, 0, Diamond, 0, 3, 0, 0, 0),
		card("t1_d8", 1, 1, Diamond, 0, 0, 4, 0, 0),

		// Sapphire (8)
		card("t1_s1", 1, 0, Sapphire, 1, 0, 1, 1, 1),
		card("t1_s2", 1, 0, Sapphire, 1, 0, 1, 2, 1),
		card("t1_s3", 1, 0, Sapphire, 1, 0, 2, 2, 0),
		card("t1_s4", 1, 0, Sapphire, 0, 1, 3, 1, 0),
		card("t1_s5", 1, 0, Sapphire, 1, 0, 0, 0, 2),
		card("t1_s6", 1, 0, Sapphire, 0, 0, 2, 0, 2),
		card("t1_s7", 1, 0, Sapphire, 0, 0, 0, 0, 3),
		card("t1_s8", 1, 1, Sapphire, 0, 0, 0, 4, 0),

		// Emerald (8)
		card("t1_e1", 1, 0, Emerald, 1, 1, 0, 1, 1),
		card("t1_e2", 1, 0, Emerald, 1, 1, 0, 1, 2),
		card("t1_e3", 1, 0, Emerald, 0, 1, 0, 2, 2),
		card("t1_e4", 1, 0, Emerald, 1, 3, 1, 0, 0),
		card("t1_e5", 1, 0, Emerald, 2, 1, 0, 0, 0),
		card("t1_e6", 1, 0, Emerald, 0, 2, 0, 2, 0),
		card("t1_e7", 1, 0, Emerald, 0, 0, 0, 3, 0),
		card("t1_e8", 1, 1, Emerald, 0, 0, 0, 0, 4),

		// Ruby (8)
		card("t1_r1", 1, 0, Ruby, 1, 1, 1, 0, 1),
		card("t1_r2", 1, 0, Ruby, 2, 1, 1, 0, 1),
		card("t1_r3", 1, 0, Ruby, 2, 0, 1, 0, 2),
		card("t1_r4", 1, 0, Ruby, 1, 0, 0, 1, 3),
		card("t1_r5", 1, 0, Ruby, 0, 2, 1, 0, 0),
		card("t1_r6", 1, 0, Ruby, 2, 0, 0, 2, 0),
		card("t1_r7", 1, 0, Ruby, 3, 0, 0, 0, 0),
		card("t1_r8", 1, 1, Ruby, 4, 0, 0, 0, 0),
	}
}

// GetAllTier2Cards mengembalikan 30 kartu Tier 2 resmi Splendor.
func GetAllTier2Cards() []Card {
	return []Card{
		// Onyx (6)
		card("t2_o1", 2, 1, Onyx, 3, 2, 2, 0, 0),
		card("t2_o2", 2, 1, Onyx, 3, 0, 3, 0, 2),
		card("t2_o3", 2, 2, Onyx, 0, 1, 4, 2, 0),
		card("t2_o4", 2, 2, Onyx, 0, 0, 5, 3, 0),
		card("t2_o5", 2, 2, Onyx, 5, 0, 0, 0, 0),
		card("t2_o6", 2, 3, Onyx, 0, 0, 0, 0, 6),

		// Diamond (6)
		card("t2_d1", 2, 1, Diamond, 0, 0, 3, 2, 2),
		card("t2_d2", 2, 1, Diamond, 2, 3, 0, 3, 0),
		card("t2_d3", 2, 2, Diamond, 0, 0, 1, 4, 2),
		card("t2_d4", 2, 2, Diamond, 0, 0, 0, 5, 3),
		card("t2_d5", 2, 2, Diamond, 0, 0, 0, 5, 0),
		card("t2_d6", 2, 3, Diamond, 6, 0, 0, 0, 0),

		// Sapphire (6)
		card("t2_s1", 2, 1, Sapphire, 0, 2, 2, 3, 0),
		card("t2_s2", 2, 1, Sapphire, 0, 2, 3, 0, 3),
		card("t2_s3", 2, 2, Sapphire, 5, 3, 0, 0, 0),
		card("t2_s4", 2, 2, Sapphire, 2, 0, 0, 1, 4),
		card("t2_s5", 2, 2, Sapphire, 0, 5, 0, 0, 0),
		card("t2_s6", 2, 3, Sapphire, 0, 6, 0, 0, 0),

		// Emerald (6)
		card("t2_e1", 2, 1, Emerald, 3, 0, 2, 3, 0),
		card("t2_e2", 2, 1, Emerald, 2, 3, 0, 0, 2),
		card("t2_e3", 2, 2, Emerald, 4, 2, 0, 0, 1),
		card("t2_e4", 2, 2, Emerald, 0, 5, 3, 0, 0),
		card("t2_e5", 2, 2, Emerald, 0, 0, 5, 0, 0),
		card("t2_e6", 2, 3, Emerald, 0, 0, 6, 0, 0),

		// Ruby (6)
		card("t2_r1", 2, 1, Ruby, 2, 0, 0, 2, 3),
		card("t2_r2", 2, 1, Ruby, 0, 3, 0, 2, 3),
		card("t2_r3", 2, 2, Ruby, 1, 4, 2, 0, 0),
		card("t2_r4", 2, 2, Ruby, 3, 0, 0, 0, 5),
		card("t2_r5", 2, 2, Ruby, 0, 0, 0, 0, 5),
		card("t2_r6", 2, 3, Ruby, 0, 0, 0, 6, 0),
	}
}

// GetAllTier3Cards mengembalikan 20 kartu Tier 3 resmi Splendor.
func GetAllTier3Cards() []Card {
	return []Card{
		// Onyx (4)
		card("t3_o1", 3, 3, Onyx, 3, 3, 5, 3, 0),
		card("t3_o2", 3, 4, Onyx, 0, 0, 0, 7, 0),
		card("t3_o3", 3, 4, Onyx, 0, 0, 3, 6, 3),
		card("t3_o4", 3, 5, Onyx, 0, 0, 0, 7, 3),

		// Diamond (4)
		card("t3_d1", 3, 3, Diamond, 0, 3, 3, 5, 3),
		card("t3_d2", 3, 4, Diamond, 0, 0, 0, 0, 7),
		card("t3_d3", 3, 4, Diamond, 3, 0, 0, 3, 6),
		card("t3_d4", 3, 5, Diamond, 3, 0, 0, 0, 7),

		// Sapphire (4)
		card("t3_s1", 3, 3, Sapphire, 3, 0, 3, 3, 5),
		card("t3_s2", 3, 4, Sapphire, 7, 0, 0, 0, 0),
		card("t3_s3", 3, 4, Sapphire, 6, 3, 0, 0, 3),
		card("t3_s4", 3, 5, Sapphire, 7, 3, 0, 0, 0),

		// Emerald (4)
		card("t3_e1", 3, 3, Emerald, 5, 3, 0, 3, 3),
		card("t3_e2", 3, 4, Emerald, 0, 7, 0, 0, 0),
		card("t3_e3", 3, 4, Emerald, 3, 6, 3, 0, 0),
		card("t3_e4", 3, 5, Emerald, 0, 7, 3, 0, 0),

		// Ruby (4)
		card("t3_r1", 3, 3, Ruby, 3, 5, 3, 0, 3),
		card("t3_r2", 3, 4, Ruby, 0, 0, 7, 0, 0),
		card("t3_r3", 3, 4, Ruby, 0, 3, 6, 3, 0),
		card("t3_r4", 3, 5, Ruby, 0, 0, 7, 3, 0),
	}
}

// GetAllNobles mengembalikan 10 kartu Bangsawan resmi Splendor.
func GetAllNobles() []Noble {
	return []Noble{
		noble("n1", "Catherine de Médicis", 0, 4, 4, 0, 0),
		noble("n2", "Elisabeth of Austria", 3, 3, 0, 0, 3),
		noble("n3", "Isabella of Castile", 4, 0, 0, 0, 4),
		noble("n4", "Charles V", 3, 0, 0, 3, 3),
		noble("n5", "Suleiman the Magnificent", 0, 3, 3, 3, 0),
		noble("n6", "Francis I of France", 0, 0, 3, 3, 3),
		noble("n7", "Henry VIII", 0, 0, 0, 4, 4),
		noble("n8", "Mary Stuart", 0, 0, 4, 4, 0),
		noble("n9", "Niccolò Machiavelli", 4, 4, 0, 0, 0),
		noble("n10", "Anne of Brittany", 3, 3, 3, 0, 0),
	}
}
