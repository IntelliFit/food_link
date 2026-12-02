package service

import "sort"

// The home card shows three meals. The list behind it shows what else can be eaten now, so
// that seeing more does not mean opening the chat and waiting for the model: everything
// eligible on record within range, nearest tier first and best fit first inside a tier, a
// few per place, then the user's own past meals.

const (
	// mealNearbyListMax is the most options a list request may ask for.
	mealNearbyListMax = 40
	// mealNearbyListPerVenue keeps one large canteen from filling the list.
	mealNearbyListPerVenue = 3
	// mealNearbyListHistory is how many of the user's own past meals close the list; they
	// take at most a quarter of it.
	mealNearbyListHistory = 5
)

// mealReachTierIndex is the distance tier of an option; an option without a distance (the
// user's own school, searched without a location) counts as the nearest tier.
func mealReachTierIndex(km *float64) int {
	if km == nil {
		return 0
	}
	for i, tier := range mealReachTiersKM {
		if *km <= tier {
			return i
		}
	}
	return len(mealReachTiersKM)
}

// mealNearbyList orders the eligible meals for the list page.
func mealNearbyList(eligible []groundedMeal, limit int) []groundedMeal {
	catalog, history := []groundedMeal{}, []groundedMeal{}
	for _, m := range eligible {
		if !m.evaluation.Feasible {
			continue
		}
		if m.candidate.Source == "food_record" {
			history = append(history, m)
			continue
		}
		catalog = append(catalog, m)
	}
	sort.SliceStable(catalog, func(i, j int) bool {
		a, b := catalog[i], catalog[j]
		if ta, tb := mealReachTierIndex(a.candidate.DistanceKM), mealReachTierIndex(b.candidate.DistanceKM); ta != tb {
			return ta < tb
		}
		if a.score != b.score {
			return a.score > b.score
		}
		return a.candidate.SourceID < b.candidate.SourceID
	})
	sort.SliceStable(history, func(i, j int) bool { return history[i].score > history[j].score })
	// Places leave room for the past meals that close the list: near 清华 a list of 30 was
	// full of canteen and shop dishes before the first past meal was reached (2026-12-02).
	places := limit - min(len(history), mealNearbyListHistory, limit/4)
	out, seen, perVenue := []groundedMeal{}, map[string]bool{}, map[string]int{}
	for _, m := range catalog {
		venue := mealSelectionVenue(m.candidate)
		if venue == "" {
			venue = m.candidate.SourceID
		}
		fingerprint := mealFingerprint(m.candidate)
		if len(out) >= places || seen[fingerprint] || perVenue[venue] >= mealNearbyListPerVenue {
			continue
		}
		seen[fingerprint] = true
		perVenue[venue]++
		out = append(out, m)
	}
	for i, m := range history {
		if len(out) >= limit || i >= mealNearbyListHistory {
			break
		}
		if fingerprint := mealFingerprint(m.candidate); !seen[fingerprint] {
			seen[fingerprint] = true
			out = append(out, m)
		}
	}
	return out
}
