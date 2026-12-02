package service

import (
	"testing"
	"time"

	"food_link/backend/internal/health/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// User, 2026-12-02: "不能把商家跟学校分割开来…历史餐食、学校的菜、周边商家的菜全都要考虑".
// Replay of that day near 清华: lunch was three dishes of 桃李园 although Wagas, 200 m
// farther, scored 96.6 against 98.1, and a past meal reached a card or the list only when
// canteens and shops had nothing.

func mixCanteen(id, canteen string, km, fit float64) groundedMeal {
	m := reachMeal(id, km, fit, fit)
	m.candidate.CanteenName = canteen
	return m
}

func mixShop(id, shop string, km, fit float64) groundedMeal {
	m := reachMeal(id, km, fit, fit)
	c := &m.candidate
	c.IsCampusFood, c.SchoolID, c.SchoolName, c.CanteenName, c.Floor, c.WindowName = false, "", "", "", "", ""
	c.MerchantName, c.Address = shop, shop+"的地址"
	m.evaluation.Candidate = *c
	return m
}

func mixPast(id string, fit float64) groundedMeal {
	m := reachMeal(id, 0, fit, fit)
	c := &m.candidate
	c.Source, c.DistanceKM, c.IsCampusFood, c.SchoolID, c.SchoolName, c.CanteenName = "food_record", nil, false, "", "", ""
	m.evaluation.Candidate = *c
	return m
}

func mixIDs(rows []groundedMeal) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, r.candidate.SourceID)
	}
	return out
}

func TestCardDrawsOnPastMealsCanteensAndShopsTogether(t *testing.T) {
	pool := []groundedMeal{
		mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "桃李园", 1.2, 95), mixCanteen("c3", "桃李园", 1.2, 93),
		mixShop("s1", "Wagas", 1.4, 96), mixShop("s2", "胖胖家常菜", 0.9, 88),
		mixPast("h1", 91), mixPast("h2", 90),
	}
	chosen := selectHealthBoundedMeals(pool, 3)
	require.Len(t, chosen, 3)
	assert.Equal(t, "c1", chosen[0].candidate.SourceID, "the best option of any source comes first")
	kinds := map[string]int{}
	for _, m := range chosen {
		kinds[mealCandidateSourceKind(m.candidate)]++
	}
	assert.Equal(t, map[string]int{"campus": 1, "off_campus": 1, "history": 1}, kinds, "one canteen dish, one shop dish, one past meal")
	assert.Contains(t, mixIDs(chosen), "s1")
	assert.Contains(t, mixIDs(chosen), "h1")
}

func TestAPastMealCanBeTheFirstOption(t *testing.T) {
	chosen := selectHealthBoundedMeals([]groundedMeal{mixCanteen("c1", "桃李园", 1.2, 80), mixShop("s1", "Wagas", 1.4, 78), mixPast("h1", 92)}, 3)
	assert.Equal(t, []string{"h1", "c1", "s1"}, mixIDs(chosen))
	// The places to eat that follow are measured against each other, not against the past meal.
	chosen = selectHealthBoundedMeals([]groundedMeal{mixCanteen("c1", "桃李园", 1.2, 70), mixShop("s1", "Wagas", 1.4, 68), mixPast("h1", 95)}, 3)
	assert.Equal(t, []string{"h1", "c1", "s1"}, mixIDs(chosen))
}

func TestASourceFarBelowTheRestGetsNoPlace(t *testing.T) {
	pool := []groundedMeal{
		mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "清芬园", 0.7, 96), mixCanteen("c3", "紫荆园", 1.3, 95),
		mixShop("s1", "花小小", 1.2, 82), mixPast("h1", 80),
	}
	assert.Equal(t, []string{"c1", "c2", "c3"}, mixIDs(selectHealthBoundedMeals(pool, 3)), "16 and 18 points worse is not near the best")
	// Near the best is enough: within mealSourceMixTolerance of the best that is left.
	pool[3] = mixShop("s1", "花小小", 1.2, 88)
	assert.Equal(t, []string{"c1", "s1", "c2"}, mixIDs(selectHealthBoundedMeals(pool, 3)))
}

func TestOnlyOnePastMealOnACard(t *testing.T) {
	chosen := selectHealthBoundedMeals([]groundedMeal{mixPast("h1", 95), mixPast("h2", 94), mixPast("h3", 93), mixCanteen("c1", "桃李园", 1.2, 90)}, 3)
	assert.Equal(t, []string{"h1", "c1"}, mixIDs(chosen))
	assert.Equal(t, []string{"h1"}, mixIDs(selectHealthBoundedMeals([]groundedMeal{mixPast("h1", 95), mixPast("h2", 94)}, 3)), "past meals alone: still one")
}

func TestAnotherPlaceComesBeforeASecondDishOfTheSamePlace(t *testing.T) {
	pool := []groundedMeal{mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "桃李园", 1.2, 97), mixCanteen("c3", "清芬园", 0.7, 94), mixCanteen("c4", "紫荆园", 1.3, 93)}
	assert.Equal(t, []string{"c1", "c3", "c4"}, mixIDs(selectHealthBoundedMeals(pool, 3)))
	// One canteen is all there is nearby: its dishes still fill the card.
	only := []groundedMeal{mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "桃李园", 1.2, 97), mixCanteen("c3", "桃李园", 1.2, 96)}
	assert.Len(t, selectHealthBoundedMeals(only, 3), 3)
}

func TestTheModelJudgeIsHeldToTheSameMix(t *testing.T) {
	pool := []groundedMeal{
		mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "清芬园", 0.7, 96),
		mixShop("s1", "Wagas", 1.4, 95), mixPast("h1", 93),
	}
	// The round of each place is what the model may pick from.
	assert.ElementsMatch(t, []string{"c1", "c2", "s1", "h1"}, mixIDs(mealSelectionRound(pool, nil)))
	assert.ElementsMatch(t, []string{"s1", "h1"}, mixIDs(mealSelectionRound(pool, pool[:1])), "not a second canteen dish while a shop and a past meal are near the best")
	chosen, kept, replaced := reconcileMealArbitration(pool, []string{"c1", "h1", "s1"}, 3)
	assert.Equal(t, []string{"c1", "h1", "s1"}, mixIDs(chosen), "the model's order stands")
	assert.Len(t, kept, 3)
	assert.False(t, replaced)
}

func TestPastMealsGiveWayWhenTheUserNamesWhereToEat(t *testing.T) {
	state := newCampusDietAgentTestState("initial", nil)
	state.Question = "午饭吃什么"
	assert.False(t, mealPastMealsGiveWay(state))
	for _, change := range []func(*campusDietAgentRunState){
		func(s *campusDietAgentRunState) { s.Constraints.Scene = "takeout" },
		func(s *campusDietAgentRunState) { s.Constraints.CanteenName = "桃李园" },
	} {
		other := newCampusDietAgentTestState("initial", nil)
		other.Question = "午饭吃什么"
		change(other)
		assert.True(t, mealPastMealsGiveWay(other))
		assert.False(t, mealChatConsidersPastMeals(other))
		other.Question = "结合我的历史口味推荐外卖"
		assert.False(t, mealPastMealsGiveWay(other), "asking for one's own history keeps past meals")
	}
}

func TestChatAcceptsOnePastMealAmongTheModelsPicks(t *testing.T) {
	pool := []groundedMeal{mixCanteen("c1", "桃李园", 1.2, 90), mixShop("s1", "Wagas", 1.4, 88), mixPast("h1", 89), mixPast("h2", 87)}
	kept, rejected, why := acceptNearBestPicks(pool, []string{"h1", "c1", "h2"}, 3)
	assert.Equal(t, []string{"h1", "c1"}, mixIDs(kept), "a past meal is a pick like any other")
	assert.Equal(t, []string{"h2"}, rejected)
	assert.Equal(t, "吃过的餐已经选了一份", why["h2"])
}

func TestNearbyListKeepsRoomForPastMeals(t *testing.T) {
	rows := []groundedMeal{}
	for i := 0; i < 40; i++ {
		rows = append(rows, mixShop("s"+string(rune('a'+i%26))+string(rune('a'+i/26)), "店"+string(rune('甲'+i)), 0.5+float64(i)*0.02, 80))
	}
	for i := 0; i < 7; i++ {
		rows = append(rows, mixPast("h"+string(rune('1'+i)), 70+float64(i)))
	}
	list := mealNearbyList(rows, 30)
	require.Len(t, list, 30)
	past := 0
	for _, m := range list {
		if m.candidate.Source == "food_record" {
			past++
		}
	}
	assert.Equal(t, mealNearbyListHistory, past, "the list was full of shops before the past meals were reached")
	assert.Equal(t, "food_record", list[29].candidate.Source, "past meals still close the list")
	assert.Equal(t, "h7", list[25].candidate.SourceID, "best fit first among them")
	// A short list gives past meals at most a quarter of its places.
	assert.Len(t, mealNearbyList(rows, 4), 4)
	assert.Equal(t, "food_record", mealNearbyList(rows, 4)[3].candidate.Source)
}

// The model named a second dish of a canteen already on the card in three of three replays
// of the 2026-12-02 lunch; the whole answer was thrown away each time.
func TestOnePickOutsideTheMixIsReplacedNotTheWholeAnswer(t *testing.T) {
	pool := []groundedMeal{
		mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "清芬园", 0.7, 96),
		mixShop("s1", "Wagas", 1.4, 95), mixPast("h1", 93),
	}
	chosen, kept, replaced := reconcileMealArbitration(pool, []string{"c1", "c2", "s1"}, 3)
	assert.Equal(t, []string{"c1", "s1", "h1"}, mixIDs(chosen), "c2 gives way; the past meal completes the card")
	assert.Equal(t, map[string]bool{"c1": true, "s1": true}, kept)
	assert.True(t, replaced)
	// The model may name fewer than the rules show: the rounds complete the card.
	chosen, kept, replaced = reconcileMealArbitration(pool, []string{"h1"}, 3)
	assert.Equal(t, []string{"h1", "c1", "s1"}, mixIDs(chosen))
	assert.Equal(t, map[string]bool{"h1": true}, kept)
	assert.False(t, replaced)
	// A card of two takes the model's first two; the third was not needed, not replaced.
	chosen, kept, replaced = reconcileMealArbitration(pool, []string{"c1", "h1", "s1"}, 2)
	assert.Equal(t, []string{"c1", "h1"}, mixIDs(chosen))
	assert.Len(t, kept, 2)
	assert.False(t, replaced)
	// Nothing usable: the caller keeps the rule picker's card.
	chosen, kept, replaced = reconcileMealArbitration(pool, []string{"unknown", "c2x"}, 3)
	assert.Empty(t, chosen)
	assert.Empty(t, kept)
	assert.True(t, replaced)
}

// Variety between sources and venues never undoes variety between days.
func TestADishShownLatelyDoesNotWinAPlaceForBeingAnotherSource(t *testing.T) {
	shop := mixShop("s1", "Wagas", 1.2, 95)
	shop.recentRepeat = true
	pool := []groundedMeal{mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "清芬园", 0.7, 96), shop}
	assert.Equal(t, []string{"c1", "c2"}, mixIDs(selectHealthBoundedMeals(pool, 2)), "the shop dish was on the card these days; a fresh canteen dish is not")
	// When everything left was shown lately, the other source still comes first.
	pool[1].recentRepeat = true
	assert.Equal(t, []string{"c1", "s1"}, mixIDs(selectHealthBoundedMeals(pool, 2)))
	// The same for a venue: the other canteen's dish was shown lately.
	other := mixCanteen("c3", "清芬园", 0.7, 96)
	other.recentRepeat = true
	assert.Equal(t, []string{"c1", "c2"}, mixIDs(selectHealthBoundedMeals([]groundedMeal{mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "桃李园", 1.2, 97), other}, 2)))
}

func mixRecord(id, name string, daysAgo int) domain.FoodRecord {
	at := time.Now().AddDate(0, 0, -daysAgo)
	return domain.FoodRecord{ID: id, UserID: "user-1", MealType: "lunch", RecordTime: &at, TotalCalories: 520, TotalProtein: 30, TotalCarbs: 60, TotalFat: 14,
		Items: []map[string]any{{"name": name, "weight": 350.0}}}
}

func TestChatPutsAFewPastMealsBesideThePlacesItFound(t *testing.T) {
	state := newCampusDietAgentTestState("initial", nil)
	state.Question, state.MealContextLoaded, state.Candidates = "午饭吃什么", true, nil
	state.HistoryRecords = []domain.FoodRecord{mixRecord("r1", "香煎鸡腿饭", 3), mixRecord("r2", "番茄牛腩面", 5), mixRecord("r3", "虾仁炒饭", 7), mixRecord("r4", "卤肉饭", 9), mixRecord("r5", "香煎鸡腿饭", 11)}
	places := campusDietAgentTestCandidates(campusDietAgentSearchLimit)
	state.LastSearch = append([]DietRecommendationCandidate(nil), places...)
	output := mealAddPastMealsToSearch(state)
	require.NotNil(t, output)
	assert.Equal(t, mealChatPastMeals, output["returned"])
	require.Len(t, state.LastSearch, campusDietAgentSearchLimit, "the list keeps its size")
	assert.Equal(t, places[0].SourceID, state.LastSearch[0].SourceID, "places stay first")
	past := 0
	for i, c := range state.LastSearch {
		if c.Source == "food_record" {
			past++
			assert.GreaterOrEqual(t, i, campusDietAgentSearchLimit-mealChatPastMeals, "past meals go to the end")
			assert.Contains(t, state.Candidates, c.SourceID)
		}
	}
	assert.Equal(t, mealChatPastMeals, past)

	// "换几个": a past meal the user was already shown is not brought back.
	more := newCampusDietAgentTestState("more", nil)
	more.Question, more.MealContextLoaded = "换几个别的", true
	more.HistoryRecords, more.ExcludedSourceIDs = state.HistoryRecords, []string{"r1"}
	output = mealAddPastMealsToSearch(more)
	require.NotNil(t, output)
	for _, c := range more.LastSearch {
		assert.NotEqual(t, "r1", c.SourceID)
		assert.NotEqual(t, "r5", c.SourceID, "nor the same meal recorded on another day")
	}

	// No records, or a turn where a past meal is not an answer: nothing is added.
	none := newCampusDietAgentTestState("initial", nil)
	none.Question, none.MealContextLoaded = "午饭吃什么", true
	assert.Nil(t, mealAddPastMealsToSearch(none))
	for _, question := range []string{"附近有什么吃的", "想吃麻辣香锅"} {
		other := newCampusDietAgentTestState("initial", nil)
		other.Question, other.MealContextLoaded, other.HistoryRecords = question, true, state.HistoryRecords
		assert.Nil(t, mealAddPastMealsToSearch(other), question)
	}
}

func TestJudgeReasonShownToTheUserHasNoFieldNames(t *testing.T) {
	state := newCampusDietAgentTestState("initial", nil)
	meal := mixPast("h1", 94)
	reason := mealJudgeEvidenceReason(state, "虽为历史记录，但作为早餐搭配合理，符合first_slot_allowed_ids要求。reach_fit比其他两份高。off_campus里离得最近的一份", meal)
	assert.NotContains(t, reason, "first_slot")
	assert.NotContains(t, reason, "reach_fit")
	assert.Contains(t, reason, "算上距离后的匹配度比其他两份高")
	assert.Contains(t, reason, "餐馆里离得最近的一份")
}

// Chat replay, 2026-12-02 lunch near 清华: the server's own three were a canteen dish, a past
// meal and a restaurant dish, and the model's final three were all canteen dishes.
func TestChatDoesNotGiveThreeOfOneSourceWhenAnotherFitsAsWell(t *testing.T) {
	pool := []groundedMeal{
		mixCanteen("c1", "桃李园", 1.2, 98), mixCanteen("c2", "清芬园", 0.7, 97), mixCanteen("c3", "紫荆园", 1.2, 96),
		mixShop("s1", "Wagas", 1.4, 95), mixPast("h1", 93),
	}
	kept, rejected, why := acceptNearBestPicks(pool, []string{"c1", "c2", "c3"}, 3)
	assert.Equal(t, []string{"c1", "c2"}, mixIDs(kept), "two of one source are the model's to choose")
	assert.Equal(t, []string{"c3"}, rejected)
	assert.Equal(t, "已经有两份食堂的，餐馆、吃过的餐里有同样合适的，换一份", why["c3"])
	// The other sources are what the model is offered instead.
	request := mealPickRepairRequest(&campusDietAgentRunState{}, pool, kept, rejected, why)
	assert.Contains(t, request, "s1")
	assert.Contains(t, request, "h1")
	assert.NotContains(t, request, "c3「")
	// With a past meal kept, another past meal is not offered: it would be turned down again.
	twoPast := append(append([]groundedMeal(nil), pool...), mixPast("h2", 92))
	request = mealPickRepairRequest(&campusDietAgentRunState{}, twoPast, []groundedMeal{twoPast[0], twoPast[4]}, []string{"c3"}, why)
	assert.Contains(t, request, "s1")
	assert.NotContains(t, request, "h2「")

	// The engine completes the answer with the other sources first.
	engine := []groundedMeal{pool[2], pool[4], pool[3]}
	assert.Equal(t, []string{"c1", "c2", "h1"}, mixIDs(fillModelPicks(kept, engine, 3)), "not a third canteen dish")
	assert.Equal(t, []string{"c1", "h1", "s1"}, mixIDs(fillModelPicks(kept[:1], engine, 3)))
	assert.Equal(t, []string{"c1", "c2", "c3"}, mixIDs(fillModelPicks(kept, engine[:1], 3)), "nothing else to offer: the canteen dish fills")

	// Canteens are all that is near the best: three canteen dishes stand.
	pool[3], pool[4] = mixShop("s1", "Wagas", 1.4, 80), mixPast("h1", 70)
	kept, rejected, _ = acceptNearBestPicks(pool, []string{"c1", "c2", "c3"}, 3)
	assert.Len(t, kept, 3)
	assert.Empty(t, rejected)
}
