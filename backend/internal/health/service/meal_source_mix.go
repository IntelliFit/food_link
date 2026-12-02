package service

import (
	"math"
	"slices"
	"strings"
)

// A meal can come from three sources: the user's own past meals, canteens and shops. They
// are one pool (user, 2026-12-02: "不能把商家跟学校分割开来…历史餐食、学校的菜、周边商家的菜
// 全都要考虑"). Before, a past meal reached a card only when canteens and shops had nothing
// left, and the three places could all go to one canteen: lunch near 清华 that day was three
// dishes of 桃李园 while a restaurant 200 m farther scored 96.6 against 98.1.
//
// The best option of any source comes first. Each further place goes to a source the card
// does not show yet when that source has an option near the best that is left, then to a
// venue the card does not show yet. A source with nothing near the best gets no place.

// mealSourceMixTolerance is how far below the best option left a source that the card does
// not show yet may fit and still take the next place: near the best, the same tolerance the
// chat gives the model's own picks (mealModelPickTolerance).
const mealSourceMixTolerance = 10.0

// mealChatPastMeals is how many of the user's own past meals the chat puts beside the
// places it finds, so that they are compared and not kept for when nothing else is found.
const mealChatPastMeals = 3

// mealPreferNewSource narrows the options of a further place to the sources that the card
// does not show yet, when one of them has an option near the best left. A dish shown on the
// last days does not win a place this way while options that were not shown remain: variety
// between sources never undoes variety between days.
func mealPreferNewSource(pool []groundedMeal, shown map[string]bool) []groundedMeal {
	if len(shown) == 0 {
		return pool
	}
	best, unseen := math.Inf(-1), false
	for _, m := range pool {
		best = math.Max(best, mealReachFit(m))
		unseen = unseen || !m.recentRepeat
	}
	fresh := []groundedMeal{}
	for _, m := range pool {
		if !shown[mealCandidateSourceKind(m.candidate)] && mealReachFit(m) >= best-mealSourceMixTolerance && (!m.recentRepeat || !unseen) {
			fresh = append(fresh, m)
		}
	}
	if len(fresh) == 0 {
		return pool
	}
	return fresh
}

// mealPreferNewVenue keeps the options of a venue that the card does not show yet, when
// there are any among options that fit about equally well. A past meal has no venue. As
// with sources, a dish shown on the last days is not what brings a new venue in.
func mealPreferNewVenue(band []groundedMeal, shown map[string]bool) []groundedMeal {
	if len(shown) == 0 {
		return band
	}
	unseen := false
	for _, m := range band {
		unseen = unseen || !m.recentRepeat
	}
	other := []groundedMeal{}
	for _, m := range band {
		if !shown[mealSelectionVenue(m.candidate)] && (!m.recentRepeat || !unseen) {
			other = append(other, m)
		}
	}
	if len(other) == 0 {
		return band
	}
	return other
}

// mealThirdOfOneSource tells the chat model why a third pick of one source is not taken
// while another source has an option that fits as well.
func mealThirdOfOneSource(source string, nearBest map[string]bool) string {
	word := map[string]string{"history": "吃过的餐", "campus": "食堂的", "off_campus": "餐馆的"}
	others := []string{}
	for _, kind := range []string{"campus", "off_campus", "history"} {
		if kind != source && nearBest[kind] {
			others = append(others, strings.TrimSuffix(word[kind], "的"))
		}
	}
	return "已经有两份" + word[source] + "，" + strings.Join(others, "、") + "里有同样合适的，换一份"
}

// mealPastMealsGiveWay says whether past meals leave the choices once places are found: the
// user asked for delivery or named a place or a school, and a past meal is none of those.
// Asking for one's own history keeps them.
func mealPastMealsGiveWay(state *campusDietAgentRunState) bool {
	return !mealHistoryQuestion(state.Question) && !mealRequestsHistoryExplanation(state.Question) &&
		(state.Constraints.Scene == "takeout" || state.Constraints.CanteenName != "" || len(state.ExplicitSchools) > 0)
}

// mealChatConsidersPastMeals says whether a chat turn that searches for places should also
// weigh the user's own past meals. Not when the user asks for what is around them, names a
// place, a school or a dish, wants delivery, or is on campus.
func mealChatConsidersPastMeals(state *campusDietAgentRunState) bool {
	return state != nil && campusDietAgentIsSearchIntent(state.Intent) && len(state.HistoryRecords) > 0 &&
		state.Constraints.Scene != "campus" && !mealPastMealsGiveWay(state) &&
		!mealRequestsNearbyOnly(state.Question) && mealNamedDish(state.Question) == ""
}

// mealAddPastMealsToSearch puts the best few past meals among this turn's candidates and
// returns what the model is told about them: the same rows a search_history_meals call
// returns. The places found stay first in the list the fallback picks from.
func mealAddPastMealsToSearch(state *campusDietAgentRunState) map[string]any {
	if !mealChatConsidersPastMeals(state) {
		return nil
	}
	added, seen := []DietRecommendationCandidate{}, map[string]bool{}
	for _, c := range state.LastSearch {
		seen[mealFingerprint(c)] = true
	}
	past := mealHistoryCandidates(state)
	if state.Intent == "more" {
		// As in search_history_meals: what the user was already shown is not offered again.
		for _, c := range past {
			if slices.Contains(state.ExcludedSourceIDs, c.SourceID) {
				seen[mealFingerprint(c)] = true
			}
		}
	}
	for _, c := range mealHarnessRank(state, past) {
		if key := mealFingerprint(c); !seen[key] && len(added) < mealChatPastMeals {
			seen[key] = true
			added = append(added, c)
		}
	}
	if len(added) == 0 {
		return nil
	}
	if state.Candidates == nil {
		state.Candidates = map[string]DietRecommendationCandidate{}
	}
	for _, c := range added {
		state.Candidates[c.SourceID] = c
	}
	// Room is made at the end of the list, not the front.
	places := state.LastSearch
	if keep := campusDietAgentSearchLimit - len(added); len(places) > keep {
		places = places[:keep]
	}
	state.LastSearch = mergeCampusDietCandidates(places, added, campusDietAgentSearchLimit)
	return map[string]any{"returned": len(added), "candidates": campusDietAgentToolCandidates(added, true, state),
		"note": "本人吃过的餐，和上面查到的食堂、餐馆放在一起比较，不偏向哪一种；最多选一份。仅证明本人当日记录过，份量是当次实际摄入量，不证明现在能买到。"}
}
