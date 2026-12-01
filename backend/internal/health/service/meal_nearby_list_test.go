package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// User, 2026-12-02: three options are not enough to choose from, and asking for more should
// not mean opening the chat. The card links to a longer list: everything on record that can
// be eaten now, nearest first, a few per place.
func TestNearbyListIsNearFirstWithAFewPerPlace(t *testing.T) {
	at := func(id, title, canteen string, km, fit float64) groundedMeal {
		m := reachMeal(id, km, fit, fit)
		m.candidate.Title, m.candidate.CanteenName = title, canteen
		return m
	}
	history := reachMeal("h", 0, 60, 60)
	history.candidate.Source, history.candidate.DistanceKM, history.candidate.Title = "food_record", nil, "我吃过的鸡肉饭"
	rows := []groundedMeal{
		at("far", "杂粮粥套餐", "和园一食堂", 4.8, 100),
		at("a1", "牛肉饼", "清芬园", 0.7, 79), at("a2", "小米粥", "清芬园", 0.7, 70), at("a3", "肉包", "清芬园", 0.7, 72), at("a4", "豆浆油条", "清芬园", 0.7, 60),
		at("b1", "大馄饨", "桃李园", 1.2, 82),
		at("mid", "鸡蛋灌饼", "学一食堂", 2.4, 90),
		history,
	}
	ids := func(list []groundedMeal) []string {
		out := []string{}
		for _, m := range list {
			out = append(out, m.candidate.SourceID)
		}
		return out
	}
	list := mealNearbyList(rows, 40)
	// Walking range first (best fit first inside it), then farther, then the user's own meals;
	// at most three from one place.
	assert.Equal(t, []string{"b1", "a1", "a3", "a2", "mid", "far", "h"}, ids(list))
	assert.Len(t, mealNearbyList(rows, 3), 3)
	assert.Empty(t, mealNearbyList(nil, 40))
}

func TestPreviewListLimitIsValidated(t *testing.T) {
	svc := NewStatsService(&mockStatsRepo{}, nil)
	_, err := svc.PreviewMeals(context.Background(), "u1", MealPreviewInput{MealType: "lunch", ListLimit: 500})
	require.Error(t, err)
	_, err = svc.PreviewMeals(context.Background(), "u1", MealPreviewInput{MealType: "lunch", ListLimit: -1})
	require.Error(t, err)
}
