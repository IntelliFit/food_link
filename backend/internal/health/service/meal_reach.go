package service

import (
	"math"
	"regexp"
)

// How far a venue is decides whether a recommendation is usable. 2026-11-24 20:50 near 清华
// the home card offered 中国农业大学 canteens 3–5 km away: distance cost 2 points per km, and
// a far dish with a higher health fit set the comparison band alone, so nearer options never
// competed with it. Distances are straight-line estimates, so these are engineering
// tolerances, not travel times.

const (
	// mealWalkableKM is an ordinary walk to a meal; within it distance hardly matters.
	mealWalkableKM = 1.2
	// mealReachDiscountPerKM lowers the health fit used for comparing options, per km
	// beyond the walk, up to mealReachDiscountMax.
	mealReachDiscountPerKM = 3.0
	mealReachDiscountMax   = 8.0
)

// mealDistancePenalty is what a venue's distance costs in the selection score: 2 points per
// km on foot as before, then steeply (3 km = 15, 5 km = 24, the most).
func mealDistancePenalty(km float64) float64 {
	walk := mealWalkableKM * 2
	switch {
	case km <= 0:
		return 0
	case km <= mealWalkableKM:
		return km * 2
	case km <= 3:
		return walk + (km-mealWalkableKM)*7
	}
	return math.Min(24, walk+(3-mealWalkableKM)*7+(km-3)*4.5)
}

// mealReachDiscount is how many health-fit points a venue beyond walking range gives up when
// options are compared: a dish 3 km away must be clearly better, not marginally better, to
// keep nearer dishes out of the comparison. A venue without a distance is not discounted.
func mealReachDiscount(km *float64) float64 {
	if km == nil || *km <= mealWalkableKM {
		return 0
	}
	return math.Min(mealReachDiscountMax, roundDietNumber((*km-mealWalkableKM)*mealReachDiscountPerKM))
}

// mealReachFit is the health fit used to compare options that are different distances away.
// The health fit shown to the user and the engine's evaluation are unchanged.
func mealReachFit(m groundedMeal) float64 {
	return m.evaluation.Scores.HealthFit - mealReachDiscount(m.candidate.DistanceKM)
}

// mealOwnSchoolBonus prefers the canteens of the school in the user's profile when scores
// are close: they know the place and can pay there. Without a location the profile school
// is the whole search scope, as before.
func mealOwnSchoolBonus(state *campusDietAgentRunState, c DietRecommendationCandidate) float64 {
	if state == nil || state.School.ID == "" || c.SchoolID != state.School.ID {
		return 0
	}
	if state.Location == nil {
		return 10
	}
	return 5
}

// "远一点也行", "打车去": the user accepts a longer trip.
var mealAcceptsFarVenues = regexp.MustCompile(`远(?:一)?点(?:也|都)?(?:行|可以|没关系|无所谓)|不怕远|远的也|可以远|打车|开车|骑车|骑行`)

// Reach comes before nutrition. 2026-12-02 06:38 near 清华 the breakfast card offered
// "粥 + 茶叶蛋 + 豆浆" at 中国农业大学, 3.1 and 4.8 km away, although 18 breakfasts were on
// record within 1.5 km: the far combinations scored 98–100 on health fit against 74–85
// nearby, and the reach discount and the detour rule only helped when the scores were close.
// Options are now taken from the nearest distance tier that holds a real choice; the health
// fit ranks within that tier and never reaches past it.
var mealReachTiersKM = []float64{1.5, 3, 5}

// mealReachTierOptions is how many different meals a tier needs before the search stops there.
const mealReachTierOptions = 2

// mealKeepNearestTier keeps the located options of the nearest tier that holds at least
// mealReachTierOptions different meals and drops the ones farther away. The user's own past
// meals and options without a distance always stay. tierKM is the tier used: 0 when nothing
// is located or the rule does not apply (delivery, a place the user named, a user who
// accepts a longer trip), the widest tier when no tier holds a choice (nothing is dropped).
func mealKeepNearestTier(state *campusDietAgentRunState, pool []groundedMeal) (kept []groundedMeal, dropped map[string]bool, tierKM float64) {
	if state == nil || state.Constraints.Scene == "takeout" || state.Constraints.CanteenName != "" || len(state.ExplicitSchools) > 0 || mealAcceptsFarVenues.MatchString(state.Question) {
		return pool, nil, 0
	}
	located := func(m groundedMeal) bool {
		return m.candidate.Source != "food_record" && m.candidate.DistanceKM != nil && m.evaluation.Feasible
	}
	hasLocated := false
	for _, m := range pool {
		hasLocated = hasLocated || located(m)
	}
	if !hasLocated {
		return pool, nil, 0
	}
	widest := mealReachTiersKM[len(mealReachTiersKM)-1]
	for _, tier := range mealReachTiersKM {
		meals := map[string]bool{}
		for _, m := range pool {
			if located(m) && *m.candidate.DistanceKM <= tier {
				meals[mealFingerprint(m.candidate)] = true
			}
		}
		if len(meals) < mealReachTierOptions || tier == widest {
			continue
		}
		dropped = map[string]bool{}
		for _, m := range pool {
			if located(m) && *m.candidate.DistanceKM > tier {
				dropped[m.candidate.SourceID] = true
				continue
			}
			kept = append(kept, m)
		}
		return kept, dropped, tier
	}
	return pool, nil, widest
}

// mealReachNotice tells the user that the options are not all within walking range.
func mealReachNotice(state *campusDietAgentRunState, tierKM float64) string {
	if tierKM <= mealReachTiersKM[0] {
		return ""
	}
	return "步行范围内收录的" + mealTypeLabel(mealClosedMealType(state)) + "不多，有的要走远一些。"
}

// mealDropDetours is mealKeepNearestTier for callers that only need what was removed.
func mealDropDetours(state *campusDietAgentRunState, pool []groundedMeal) ([]groundedMeal, map[string]bool) {
	kept, dropped, _ := mealKeepNearestTier(state, pool)
	return kept, dropped
}
