package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 2026-11-24 20:50 near 清华: the home card offered 中国农业大学 canteens about 3–5 km away.
// Distance cost 2 points per km (3 km = 6 points), and a far dish with a higher health fit
// set the comparison band alone, so nearer options never competed.

func reachMeal(id string, km, fit, score float64) groundedMeal {
	c := campusDietAgentTestCandidate(id, "菜-"+id, 500, 30)
	c.DistanceKM = &km
	return groundedMeal{candidate: c, score: score, evaluation: dietDecisionEvaluation{Candidate: c, Feasible: true, Scores: DietDecisionScorecard{HealthFit: fit, Version: dietDecisionEngineVersion}}}
}

func TestDistanceCostsLittleOnFootAndMuchBeyond(t *testing.T) {
	assert.Zero(t, mealDistancePenalty(0))
	assert.InDelta(t, 1.4, mealDistancePenalty(0.7), 0.01, "a short walk costs as before")
	assert.Greater(t, mealDistancePenalty(3), 14.0, "3 km used to cost 6")
	assert.Greater(t, mealDistancePenalty(5), mealDistancePenalty(3))
	assert.LessOrEqual(t, mealDistancePenalty(40), 24.0)
	for km := 0.1; km < 10; km += 0.1 {
		assert.GreaterOrEqual(t, mealDistancePenalty(km+0.1), mealDistancePenalty(km), "never cheaper when farther")
	}

	assert.Zero(t, mealReachDiscount(nil), "a venue without a distance is not discounted")
	near, far, veryFar := 0.9, 3.0, 9.0
	assert.Zero(t, mealReachDiscount(&near))
	assert.InDelta(t, 5.4, mealReachDiscount(&far), 0.01)
	assert.Equal(t, 8.0, mealReachDiscount(&veryFar))
}

func TestANearOptionCompetesWithASlightlyBetterFarOne(t *testing.T) {
	far := reachMeal("far", 3.0, 80, 80-mealDistancePenalty(3.0))
	near := reachMeal("near", 0.7, 73, 73-mealDistancePenalty(0.7))
	round := mealSelectionRound([]groundedMeal{far, near}, nil)
	require.Len(t, round, 2, "7 points better but 3 km away does not shut the near one out")
	chosen := selectHealthBoundedMeals([]groundedMeal{far, near}, 1)
	require.Len(t, chosen, 1)
	assert.Equal(t, "near", chosen[0].candidate.SourceID)

	// Clearly better food is still worth the trip.
	muchBetter := reachMeal("far", 3.0, 92, 92-mealDistancePenalty(3.0))
	round = mealSelectionRound([]groundedMeal{muchBetter, near}, nil)
	require.Len(t, round, 1)
	assert.Equal(t, "far", round[0].candidate.SourceID)

	// The chat's wider band uses the same reach-adjusted fit.
	ids := mealNearBestIDs([]groundedMeal{reachMeal("far", 3.0, 84, 0), reachMeal("near", 0.7, 70, 0)})
	assert.True(t, ids["near"], "84 at 3 km compares as 78.6, so 70 is within 10")
	kept, rejected, _ := acceptNearBestPicks([]groundedMeal{reachMeal("far", 3.0, 84, 0), reachMeal("near", 0.7, 70, 0)}, []string{"near"}, 3)
	assert.Len(t, kept, 1)
	assert.Empty(t, rejected)
}

func TestOwnSchoolIsPreferredWhenScoresAreClose(t *testing.T) {
	state := newCampusDietAgentTestState("initial", nil)
	own := campusDietAgentTestCandidate("own", "本校菜", 500, 30)
	other := campusDietAgentTestCandidate("other", "外校菜", 500, 30)
	other.SchoolID, other.SchoolName = "school-cau", "中国农业大学"
	assert.Equal(t, 10.0, mealOwnSchoolBonus(state, own), "without a location the profile school is the search scope")
	assert.Zero(t, mealOwnSchoolBonus(state, other))
	state.Location = campusDietAgentTestLocation()
	assert.Equal(t, 5.0, mealOwnSchoolBonus(state, own))
	assert.Zero(t, mealOwnSchoolBonus(state, other))
	state.School.ID = ""
	assert.Zero(t, mealOwnSchoolBonus(state, own), "no profile school, no preference")
}

// 2026-12-02 06:38 near 清华 (prod and the latest code alike): the breakfast card offered
// "粥 + 茶叶蛋 + 豆浆" at 中国农业大学, 3.1 and 4.8 km away, although 18 breakfasts were on
// record within 1.5 km (清芬园 0.7 km, 桃李园 1.2 km, 嘉和一品 0.9 km). The far combinations
// scored 98–100 on health fit against 74–85 nearby, and a large enough gap in health fit beat
// any distance. Nobody walks 3 km to another university's canteen for breakfast: what can be
// reached comes first, and nutrition chooses within it.
func TestReachComesBeforeNutrition(t *testing.T) {
	state := newCampusDietAgentTestState("initial", nil)
	ids := func(rows []groundedMeal) []string {
		out := []string{}
		for _, r := range rows {
			out = append(out, r.candidate.SourceID)
		}
		return out
	}
	far := reachMeal("far", 4.8, 100, 0)
	near1, near2 := reachMeal("near1", 0.9, 74, 0), reachMeal("near2", 1.2, 79, 0)

	// Two different meals within walking range: only those are offered, however good the far one is.
	kept, dropped, tier := mealKeepNearestTier(state, []groundedMeal{far, near1, near2})
	assert.Equal(t, []string{"near1", "near2"}, ids(kept))
	assert.True(t, dropped["far"])
	assert.Equal(t, 1.5, tier)
	assert.Empty(t, mealReachNotice(state, tier))

	// One meal nearby is not a choice: the range widens one step at a time.
	mid := reachMeal("mid", 2.4, 80, 0)
	kept, dropped, tier = mealKeepNearestTier(state, []groundedMeal{far, near1, mid})
	assert.Equal(t, []string{"near1", "mid"}, ids(kept))
	assert.True(t, dropped["far"])
	assert.Equal(t, 3.0, tier)
	state.MealContext.MealType = "breakfast"
	assert.Equal(t, "步行范围内收录的早餐不多，有的要走远一些。", mealReachNotice(state, tier))

	// Nothing closer: the far ones are all there is, and the card says so.
	kept, dropped, tier = mealKeepNearestTier(state, []groundedMeal{far, reachMeal("far2", 3.6, 90, 0)})
	assert.Len(t, kept, 2)
	assert.Empty(t, dropped)
	assert.Equal(t, 5.0, tier)

	// The user's own past meals and options without a distance are never dropped for distance.
	history := reachMeal("h", 0, 60, 0)
	history.candidate.Source, history.candidate.DistanceKM = "food_record", nil
	unlocated := reachMeal("u", 0, 70, 0)
	unlocated.candidate.DistanceKM = nil
	kept, _, _ = mealKeepNearestTier(state, []groundedMeal{far, near1, near2, history, unlocated})
	assert.Equal(t, []string{"near1", "near2", "h", "u"}, ids(kept))
	// Without any located option there is nothing to tier.
	kept, dropped, tier = mealKeepNearestTier(state, []groundedMeal{history, unlocated})
	assert.Len(t, kept, 2)
	assert.Empty(t, dropped)
	assert.Zero(t, tier)

	// Delivery, a place the user named, and a user who accepts a longer trip are left alone.
	for _, change := range []func(*campusDietAgentRunState){
		func(s *campusDietAgentRunState) { s.Constraints.Scene = "takeout" },
		func(s *campusDietAgentRunState) { s.Constraints.CanteenName = "和园一食堂" },
		func(s *campusDietAgentRunState) { s.Question = "远一点也行，推荐点好的" },
	} {
		other := newCampusDietAgentTestState("initial", nil)
		change(other)
		kept, dropped, _ = mealKeepNearestTier(other, []groundedMeal{far, near1, near2})
		assert.Len(t, kept, 3)
		assert.Empty(t, dropped)
	}
	// The wrapper the chat uses reports the same.
	_, detours := mealDropDetours(state, []groundedMeal{far, near1, near2})
	assert.True(t, detours["far"])
}

// Replay of 2026-11-24 20:50 on the tier rule: the third option, 饭团豆浆套餐, had a health
// fit of 27 beside 70 and 74. It was there only to make three.
func TestCardIsNotFilledWithAMealThatFitsFarWorse(t *testing.T) {
	a, b, poor := reachMeal("a", 0.9, 80, 80), reachMeal("b", 1.2, 76, 76), reachMeal("poor", 1.4, 40, 40)
	a.candidate.Title, b.candidate.Title, poor.candidate.Title = "番茄牛腩饭", "鸡肉荞麦面", "饭团豆浆套餐"
	history := reachMeal("h", 0, 60, 60)
	history.candidate.Source, history.candidate.DistanceKM, history.candidate.Title = "food_record", nil, "我吃过的鸡肉饭"
	ids := func(rows []groundedMeal) []string {
		out := []string{}
		for _, r := range rows {
			out = append(out, r.candidate.SourceID)
		}
		return out
	}
	assert.Equal(t, []string{"a", "b", "h"}, ids(selectHealthBoundedMeals([]groundedMeal{a, b, poor, history}, 3)), "the user's own meal is the third option, not the poor one")
	assert.Equal(t, []string{"a", "b"}, ids(selectHealthBoundedMeals([]groundedMeal{a, b, poor}, 3)), "two good options are enough")
	// A close third is still offered.
	close := reachMeal("c", 1.3, 66, 66)
	close.candidate.Title = "清汤馄饨"
	assert.Len(t, selectHealthBoundedMeals([]groundedMeal{a, b, close}, 3), 3)
}
