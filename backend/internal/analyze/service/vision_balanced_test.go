package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"food_link/backend/pkg/config"
	"github.com/stretchr/testify/require"
)

type balancedChannels struct {
	wanjie, wanjie35, openlux, openluxPrecision, a6 *channelFixture
}

func newBalancedRoutingService(t *testing.T, c balancedChannels) *AnalyzeService {
	t.Helper()
	ordinary, precision := balancedHedgeDelayOrdinary, balancedHedgeDelayPrecision
	balancedHedgeDelayOrdinary, balancedHedgeDelayPrecision = 80*time.Millisecond, 80*time.Millisecond
	t.Cleanup(func() { balancedHedgeDelayOrdinary, balancedHedgeDelayPrecision = ordinary, precision })
	s := NewAnalyzeService(nil, c.wanjie, nil)
	if c.wanjie35 != nil {
		s.ConfigureGemini35LLMClient(c.wanjie35)
	}
	s.ConfigureOpenLuxGeminiLLMClients(fixtureClient(c.openlux), fixtureClient(c.openluxPrecision))
	s.ConfigureA6VisionRouting("", "", config.VisionRoutingConfig{BalancedRoutingEnabled: true, ResponseWaitSeconds: 5})
	s.visionChannels.a6 = fixtureClient(c.a6)
	return s
}

// fixtureClient keeps a missing fixture an unconfigured (nil) client instead
// of a typed nil the router would call.
func fixtureClient(f *channelFixture) LLMClient {
	if f == nil {
		return nil
	}
	return f
}

func standardVisionCtx() context.Context {
	return WithVisionRequest(context.Background(), defaultExecutionMode, "task-balanced", false)
}

func TestBalancedVisionOrdinaryPrefersA6(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("万界米饭")},
		openlux: &channelFixture{result: channelFood("米饭")},
		a6:      &channelFixture{result: channelFood("a6米饭")},
	}
	s := newBalancedRoutingService(t, c)

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiPrimaryUpstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiA6Upstream, outcome.upstream)
	require.False(t, outcome.hedgeLaunched)
	require.Zero(t, c.wanjie.calls.Load(), "the slowest channel must not be contacted when the leader answers")
	require.Zero(t, c.openlux.calls.Load())
}

func TestBalancedVisionOrdinaryChannelOrderIsConfigurable(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	s.ConfigureA6VisionRouting("", "", config.VisionRoutingConfig{BalancedRoutingEnabled: true, ResponseWaitSeconds: 5, OrdinaryChannelOrder: " OpenLux , a6 "})
	s.visionChannels.a6 = fixtureClient(c.a6)
	require.Equal(t, openLuxGemini3Route, s.SelectFoodImageModel(defaultExecutionMode, "task"))
	for _, raw := range []string{"", "bogus", "a6", "openlux"} {
		require.Equal(t, map[string]string{"": "a6,openlux", "bogus": "a6,openlux", "a6": "a6,openlux", "openlux": "openlux,a6"}[raw], normalizeOrdinaryChannelOrder(raw), raw)
	}
}

func TestBalancedVisionPrecisionPrefersOpenLux(t *testing.T) {
	c := balancedChannels{
		wanjie35:         &channelFixture{result: channelFood("红烧肉")},
		openluxPrecision: &channelFixture{result: channelFood("openlux红烧肉")},
		a6:               &channelFixture{result: channelFood("a6红烧肉")},
	}
	s := newBalancedRoutingService(t, c)
	ctx := WithVisionRequest(context.Background(), precisionExecutionMode, "session-1", false)

	outcome, err := s.runBalancedGeminiVision(ctx, "precision", geminiOpenLuxUpstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, nil)
	require.NoError(t, err)
	require.Equal(t, geminiOpenLuxUpstream, outcome.upstream)
	require.Equal(t, precisionGeminiFlashModel, outcome.model)
	require.Zero(t, c.a6.calls.Load())
	require.Zero(t, c.wanjie35.calls.Load(), "Wanjie is only the last resort")
}

func TestBalancedVisionHedgesWhenLeaderIsSlowAndCancelsIt(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("万界米饭")},
		openlux: &channelFixture{result: channelFood("米饭")},
		a6:      &channelFixture{delay: 3 * time.Second, result: channelFood("slow"), canceled: make(chan struct{}, 4)},
	}
	s := newBalancedRoutingService(t, c)
	start := time.Now()

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiOpenLuxUpstream, outcome.upstream)
	require.True(t, outcome.hedgeLaunched)
	require.Less(t, time.Since(start), time.Second, "the hedge must not wait for the slow leader")
	select {
	case <-c.a6.canceled:
	case <-time.After(time.Second):
		t.Fatal("the slow leader was not cancelled")
	}
	require.Zero(t, c.wanjie.calls.Load())
}

func TestBalancedVisionSwitchesImmediatelyWhenLeaderFails(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("万界米饭")},
		openlux: &channelFixture{result: channelFood("米饭")},
		a6:      &channelFixture{err: errors.New("upstream 500")},
	}
	s := newBalancedRoutingService(t, c)
	balancedHedgeDelayOrdinary = time.Minute

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiOpenLuxUpstream, outcome.upstream)
	require.Error(t, outcome.primaryError)
}

func TestBalancedVisionReportsAllChannelsFailing(t *testing.T) {
	failing := func() *channelFixture { return &channelFixture{result: map[string]any{"items": []any{}}} }
	c := balancedChannels{wanjie: failing(), openlux: failing(), a6: failing()}
	s := newBalancedRoutingService(t, c)

	_, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiOpenLuxUpstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.ErrorIs(t, err, ErrEmptyFoodAnalysisResult)
	for _, f := range []*channelFixture{c.wanjie, c.openlux, c.a6} {
		require.EqualValues(t, 1, f.calls.Load(), "each channel is tried once, never retried; no food found is not worth the backup model")
	}
}

func TestBalancedVisionDemotesRecentlyFailingChannel(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("万界米饭")},
		openlux: &channelFixture{result: channelFood("openlux米饭")},
		a6:      &channelFixture{result: channelFood("米饭")},
	}
	s := newBalancedRoutingService(t, c)
	key := channelKey(defaultExecutionMode, geminiA6Upstream, gemini3FlashModel)
	now := time.Now()
	// 3 of 10 recent attempts failed, without three in a row tripping the circuit.
	for _, failed := range []bool{true, false, true, false, true, false, false, false, false, false} {
		var err error
		if failed {
			err = errors.New("upstream 500")
		}
		s.visionChannels.record(key, time.Second, err, now)
	}

	require.Equal(t, openLuxGemini3Route, s.SelectFoodImageModel(defaultExecutionMode, "task-1"))
	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiOpenLuxUpstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiOpenLuxUpstream, outcome.upstream)
	require.Zero(t, c.a6.calls.Load())
}

func TestBalancedVisionSelectsLeadingChannelForEveryTask(t *testing.T) {
	c := balancedChannels{
		wanjie: &channelFixture{}, wanjie35: &channelFixture{}, openlux: &channelFixture{}, openluxPrecision: &channelFixture{}, a6: &channelFixture{},
	}
	s := newBalancedRoutingService(t, c)
	for _, key := range []string{"task-a", "task-b", "task-c", "task-d"} {
		require.Equal(t, "a6:"+gemini3FlashModel, s.SelectFoodImageModel(defaultExecutionMode, key))
		require.Equal(t, "openlux:"+precisionGeminiFlashModel, s.SelectFoodImageModel(precisionExecutionMode, key))
	}
}

func TestBalancedVisionDemotesChannelThatTurnsSlowWithoutFailing(t *testing.T) {
	c := balancedChannels{wanjie35: &channelFixture{}, openluxPrecision: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	require.Equal(t, "openlux:"+precisionGeminiFlashModel, s.SelectFoodImageModel(precisionExecutionMode, "session"), "the production prior leads with OpenLux")

	key := channelKey(precisionExecutionMode, geminiOpenLuxUpstream, precisionGeminiFlashModel)
	now := time.Now()
	// OpenLux keeps losing hedges after 35s instead of failing.
	for i := 0; i < 3; i++ {
		s.visionChannels.record(key, 35*time.Second, context.Canceled, now)
	}
	require.Equal(t, "a6:"+precisionGeminiFlashModel, s.SelectFoodImageModel(precisionExecutionMode, "session"))
}

func TestBalancedVisionKeepsPriorUntilEnoughSamples(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	key := channelKey(defaultExecutionMode, geminiA6Upstream, gemini3FlashModel)
	s.visionChannels.record(key, 30*time.Second, nil, time.Now())
	s.visionChannels.record(key, 30*time.Second, nil, time.Now())
	require.Equal(t, "a6:"+gemini3FlashModel, s.SelectFoodImageModel(defaultExecutionMode, "task"), "two slow samples are not yet evidence")
	s.visionChannels.record(key, 30*time.Second, nil, time.Now())
	require.Equal(t, openLuxGemini3Route, s.SelectFoodImageModel(defaultExecutionMode, "task"))
}

func newOrdinaryModelRoutingService(t *testing.T, c balancedChannels, ordinaryModel string) *AnalyzeService {
	t.Helper()
	s := newBalancedRoutingService(t, c)
	s.ConfigureA6VisionRouting("", "", config.VisionRoutingConfig{BalancedRoutingEnabled: true, ResponseWaitSeconds: 5, OrdinaryImageModel: ordinaryModel})
	s.visionChannels.a6 = fixtureClient(c.a6)
	return s
}

func TestBalancedVisionOrdinaryPhotoUsesConfiguredModel(t *testing.T) {
	c := balancedChannels{
		wanjie:           &channelFixture{result: channelFood("万界米饭")},
		wanjie35:         &channelFixture{result: channelFood("万界3.5米饭")},
		openlux:          &channelFixture{result: channelFood("米饭")},
		openluxPrecision: &channelFixture{result: channelFood("精准米饭")},
		a6:               &channelFixture{result: channelFood("a6米饭"), args: make(chan channelCallArgs, 4)},
	}
	s := newOrdinaryModelRoutingService(t, c, precisionGeminiFlashModel)

	require.Equal(t, "a6:"+precisionGeminiFlashModel, s.SelectFoodImageModel(defaultExecutionMode, "task-1"))
	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err, "an ordinary payload must pass the ordinary validation")
	require.Equal(t, geminiA6Upstream, outcome.upstream)
	require.Equal(t, precisionGeminiFlashModel, outcome.model)
	require.Equal(t, precisionGeminiFlashModel, (<-c.a6.args).model)
	require.Zero(t, c.wanjie35.calls.Load(), "ordinary photos stay off the precision channel family")
	require.Zero(t, c.openluxPrecision.calls.Load())
}

func TestBalancedVisionOrdinaryModelKeepsWanjieOnGemini3(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("万界米饭"), args: make(chan channelCallArgs, 1)},
		openlux: &channelFixture{err: errors.New("gemini api error 500: internal")},
		a6:      &channelFixture{err: errors.New("gemini api error 500: internal"), args: make(chan channelCallArgs, 4)},
	}
	s := newOrdinaryModelRoutingService(t, c, precisionGeminiFlashModel)

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, precisionGeminiFlashModel, (<-c.a6.args).model)
	require.Equal(t, gemini35FlashModel, (<-c.a6.args).model, "the relay retries on the backup model")
	require.Equal(t, geminiPrimaryUpstream, outcome.upstream)
	require.Equal(t, gemini3FlashModel, (<-c.wanjie.args).model, "Wanjie cannot serve Gemini 3.6")
}

// TestBalancedVisionSurvivesDecember1Outage replays 2026-12-01: Gemini 3.6
// hung or returned 503 on both relays and Wanjie Gemini 3 returned 404, while
// Gemini 3.5 still answered everywhere.
func TestBalancedVisionSurvivesDecember1Outage(t *testing.T) {
	down := func(model string) func(string) (map[string]any, error) {
		return func(m string) (map[string]any, error) {
			if m == model {
				return nil, errors.New("gemini api error 503: The model service is temporarily unavailable")
			}
			return channelFood("米饭 " + m), nil
		}
	}
	c := balancedChannels{
		wanjie:   &channelFixture{err: errors.New("gemini api error 404: MODEL_NOT_FOUND")},
		wanjie35: &channelFixture{result: channelFood("万界3.5米饭")},
		openlux:  &channelFixture{byModel: down(precisionGeminiFlashModel)},
		a6:       &channelFixture{byModel: down(precisionGeminiFlashModel)},
	}
	s := newOrdinaryModelRoutingService(t, c, precisionGeminiFlashModel)

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiA6Upstream, outcome.upstream, "A6 on the backup model answers first")
	require.Equal(t, gemini35FlashModel, outcome.model)
	require.Zero(t, c.wanjie.calls.Load()+c.wanjie35.calls.Load())

	// The next photo on this pod no longer starts with Gemini 3.6, which just failed.
	plans := s.orderedBalancedPlans(defaultExecutionMode, false, true)
	require.Equal(t, gemini35FlashModel, plans[0].model)
	require.Equal(t, "a6:"+precisionGeminiFlashModel, s.SelectFoodImageModel(defaultExecutionMode, "task-2"), "the route keeps the ordinary family model")
}

func TestBalancedVisionWanjie35BeforeGemini3WhenEverythingElseFails(t *testing.T) {
	c := balancedChannels{
		wanjie:   &channelFixture{result: channelFood("万界米饭")},
		wanjie35: &channelFixture{result: channelFood("万界3.5米饭")},
		openlux:  &channelFixture{err: errors.New("gemini api error 503: unavailable")},
		a6:       &channelFixture{err: errors.New("gemini api error 503: unavailable")},
	}
	s := newOrdinaryModelRoutingService(t, c, precisionGeminiFlashModel)

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiPrimaryUpstream, outcome.upstream)
	require.Equal(t, gemini35FlashModel, outcome.model)
	require.Zero(t, c.wanjie.calls.Load(), "Wanjie Gemini 3 only runs when Wanjie 3.5 also fails")
}

func TestBalancedVisionBackupModelCanBeTurnedOff(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	s.ConfigureA6VisionRouting("", "", config.VisionRoutingConfig{BalancedRoutingEnabled: true, ResponseWaitSeconds: 5, OrdinaryImageModel: precisionGeminiFlashModel, OrdinaryBackupModel: "off"})
	s.visionChannels.a6 = fixtureClient(c.a6)
	for _, p := range s.orderedBalancedPlans(defaultExecutionMode, false, true) {
		require.NotEqual(t, gemini35FlashModel, p.model)
	}
}

func TestBalancedVisionHardFailureDemotesUntilTheChannelAnswers(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	key := channelKey(defaultExecutionMode, geminiA6Upstream, gemini3FlashModel)
	now := time.Now()

	s.visionChannels.record(key, 45*time.Second, context.DeadlineExceeded, now)
	require.False(t, s.visionChannels.recentlyHealthy(key, now.Add(9*time.Minute)), "one timeout keeps A6 off the lead even with few samples")
	require.True(t, s.visionChannels.recentlyHealthy(key, now.Add(11*time.Minute)))

	s.visionChannels.record(key, 5*time.Second, nil, now.Add(time.Minute))
	require.True(t, s.visionChannels.recentlyHealthy(key, now.Add(2*time.Minute)), "an answer restores it at once")

	other := channelKey(defaultExecutionMode, geminiOpenLuxUpstream, gemini3FlashModel)
	s.visionChannels.record(other, 5*time.Second, ErrEmptyFoodAnalysisResult, now)
	require.True(t, s.visionChannels.recentlyHealthy(other, now.Add(time.Second)), "an answer that failed validation is not a channel outage")
}

func TestBalancedVisionCircuitCooldownGrowsWithRepeatedHardFailures(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	r := s.visionChannels
	require.Equal(t, time.Minute, r.circuitCooldown(3))
	require.Equal(t, 2*time.Minute, r.circuitCooldown(4))
	require.Equal(t, 8*time.Minute, r.circuitCooldown(6))
	require.Equal(t, balancedMaxCooldown, r.circuitCooldown(20))

	key := channelKey(defaultExecutionMode, geminiOpenLuxUpstream, precisionGeminiFlashModel)
	now := time.Now()
	for i := 0; i < 5; i++ {
		r.record(key, 45*time.Second, context.DeadlineExceeded, now)
	}
	require.False(t, r.acquire(key, now.Add(3*time.Minute)), "five timeouts in a row keep the channel out for four minutes")
	require.True(t, r.acquire(key, now.Add(5*time.Minute)))
}

func TestBalancedVisionOrdinaryModelLeavesTextAndPrecisionAlone(t *testing.T) {
	c := balancedChannels{
		wanjie35:         &channelFixture{result: channelFood("红烧肉")},
		openlux:          &channelFixture{result: channelFood("米饭"), args: make(chan channelCallArgs, 1)},
		openluxPrecision: &channelFixture{result: channelFood("openlux红烧肉")},
		a6:               &channelFixture{result: channelFood("a6红烧肉")},
	}
	s := newOrdinaryModelRoutingService(t, c, precisionGeminiFlashModel)

	c.a6.args = make(chan channelCallArgs, 1)
	_, err := s.runBalancedGeminiChannels(standardVisionCtx(), "food_text", geminiA6Upstream, gemini3FlashModel, "prompt", nil, 0, nil, nil)
	require.NoError(t, err)
	require.Equal(t, gemini3FlashModel, (<-c.a6.args).model, "text analysis keeps Gemini 3 Flash")
	require.Zero(t, c.openlux.calls.Load())

	ctx := WithVisionRequest(context.Background(), precisionExecutionMode, "session-1", false)
	require.Equal(t, "openlux:"+precisionGeminiFlashModel, s.SelectFoodImageModel(precisionExecutionMode, "session-1"))
	outcome, err := s.runBalancedGeminiVision(ctx, "precision", geminiOpenLuxUpstream, precisionGeminiFlashModel, "prompt", []string{"image"}, 0, nil)
	require.NoError(t, err)
	require.Equal(t, precisionGeminiFlashModel, outcome.model, "precision runs its own plan family on Gemini 3.6")
}

func TestBalancedVisionNeverHedgesOntoLastResort(t *testing.T) {
	for _, precision := range []bool{false, true} {
		c := balancedChannels{
			wanjie:           &channelFixture{result: channelFood("万界米饭")},
			wanjie35:         &channelFixture{result: channelFood("万界米饭")},
			openlux:          &channelFixture{delay: 300 * time.Millisecond, result: channelFood("米饭")},
			openluxPrecision: &channelFixture{delay: 300 * time.Millisecond, result: channelFood("米饭")},
			a6:               &channelFixture{err: errors.New("upstream 502")},
		}
		s := newBalancedRoutingService(t, c)
		balancedHedgeDelayPrecision = 80 * time.Millisecond
		ctx, model := standardVisionCtx(), gemini3FlashModel
		if precision {
			ctx, model = WithVisionRequest(context.Background(), precisionExecutionMode, "session-1", false), precisionGeminiFlashModel
		}

		outcome, err := s.runBalancedGeminiVision(ctx, "food_image", geminiOpenLuxUpstream, model, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
		require.NoError(t, err)
		require.Equal(t, geminiOpenLuxUpstream, outcome.upstream, "the slow leader still answers")
		require.Zero(t, c.wanjie.calls.Load()+c.wanjie35.calls.Load(), "precision=%v: a slow or failed hedge while another channel runs must not reach Wanjie", precision)
	}
}

func TestBalancedVisionUsesLastResortWhenOthersFail(t *testing.T) {
	c := balancedChannels{
		wanjie:  &channelFixture{result: channelFood("米饭")},
		openlux: &channelFixture{err: errors.New("upstream 500")},
		a6:      &channelFixture{err: errors.New("upstream 502")},
	}
	s := newBalancedRoutingService(t, c)

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiOpenLuxUpstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiPrimaryUpstream, outcome.upstream)
}

func TestBalancedVisionKeepsLastResortLastWhenOthersLookUnhealthy(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, wanjie35: &channelFixture{}, openlux: &channelFixture{}, openluxPrecision: &channelFixture{}, a6: &channelFixture{}}
	s := newBalancedRoutingService(t, c)
	now := time.Now()
	for _, precision := range []bool{false, true} {
		mode, model := defaultExecutionMode, gemini3FlashModel
		if precision {
			mode, model = precisionExecutionMode, precisionGeminiFlashModel
		}
		for _, upstream := range []string{geminiOpenLuxUpstream, geminiA6Upstream} {
			key := channelKey(mode, upstream, model)
			for i := 0; i < 2; i++ {
				s.visionChannels.record(key, time.Second, errors.New("upstream 500"), now)
			}
		}
		plans := s.orderedBalancedPlans(mode, precision, true)
		require.Equal(t, geminiPrimaryUpstream, plans[len(plans)-1].upstream, "precision=%v", precision)
	}
}

func TestBalancedVisionOrdinaryModelDefaultsToGemini3(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{}, openlux: &channelFixture{}, a6: &channelFixture{}}
	for _, configured := range []string{"", "gemini-9-flash", gemini35FlashModel, gemini3FlashModel} {
		s := newOrdinaryModelRoutingService(t, c, configured)
		require.Equal(t, gemini3FlashModel, s.ordinaryImageModel(), configured)
		require.Equal(t, "a6:"+gemini3FlashModel, s.SelectFoodImageModel(defaultExecutionMode, "task"), configured)
	}
	s := newOrdinaryModelRoutingService(t, c, " "+relayGemini37FlashModel+" ")
	require.Equal(t, "a6:"+relayGemini37FlashModel, s.SelectFoodImageModel(defaultExecutionMode, "task"))
}

func TestResolveModelConfigMapsA6Gemini36Route(t *testing.T) {
	provider, model := resolveModelConfig("a6:" + precisionGeminiFlashModel)
	require.Equal(t, "gemini", provider)
	require.Equal(t, precisionGeminiFlashModel, model)
}

func TestBalancedVisionStartsWanjieWhenEveryRelayStaysSilent(t *testing.T) {
	hang := func() *channelFixture { return &channelFixture{delay: 3 * time.Second, result: channelFood("迟到")} }
	c := balancedChannels{wanjie: &channelFixture{result: channelFood("万界米饭")}, openlux: hang(), a6: hang()}
	s := newBalancedRoutingService(t, c)
	s.ConfigureA6VisionRouting("", "", config.VisionRoutingConfig{BalancedRoutingEnabled: true, ResponseWaitSeconds: 5, LastResortSilenceSeconds: 1})
	s.visionChannels.a6 = c.a6
	start := time.Now()

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err)
	require.Equal(t, geminiPrimaryUpstream, outcome.upstream)
	require.Less(t, time.Since(start), 2500*time.Millisecond, "Wanjie starts once the newest relay is silent, not after every relay times out")
	require.EqualValues(t, 2, c.a6.calls.Load(), "both models were already running on A6")
}

func TestBalancedVisionTriesChannelsEvenWhenEveryCircuitIsOpen(t *testing.T) {
	c := balancedChannels{wanjie: &channelFixture{result: channelFood("万界米饭")}, openlux: &channelFixture{result: channelFood("米饭")}, a6: &channelFixture{result: channelFood("a6米饭")}}
	s := newBalancedRoutingService(t, c)
	now := time.Now()
	for _, p := range s.orderedBalancedPlans(defaultExecutionMode, false, true) {
		key := channelKey(defaultExecutionMode, p.upstream, p.model)
		for i := 0; i < 3; i++ {
			s.visionChannels.record(key, time.Second, ErrEmptyFoodAnalysisResult, now)
		}
		require.False(t, s.visionChannels.acquire(key, now.Add(time.Second)))
	}

	outcome, err := s.runBalancedGeminiVision(standardVisionCtx(), "food_image", geminiA6Upstream, gemini3FlashModel, "prompt", []string{"image"}, 0, validateNonEmptyFoodAnalysisResult)
	require.NoError(t, err, "open circuits order channels but must not fail the photo")
	require.Equal(t, geminiA6Upstream, outcome.upstream)
}

func TestIsHardChannelFailure(t *testing.T) {
	for err, hard := range map[error]bool{
		context.DeadlineExceeded:                            true,
		errors.New("gemini api error 503: unavailable"):     true,
		errors.New("ofoxai api error 429: rate limited"):    true,
		errors.New("gemini api error 404: MODEL_NOT_FOUND"): true,
		errors.New("gemini api error 401: invalid key"):     true,
		errors.New("dial tcp: connection refused"):          true,
		errors.New("gemini api error 400: image too large"): false,
		errors.New("下载 Gemini 图片失败: HTTP 404"):              false,
		ErrEmptyFoodAnalysisResult:                          false,
		context.Canceled:                                    false,
	} {
		require.Equal(t, hard, isHardChannelFailure(err), err.Error())
	}
}
