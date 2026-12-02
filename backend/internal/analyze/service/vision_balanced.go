package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"

	"food_link/backend/pkg/llmrelay"
	"food_link/backend/pkg/logger"
	"food_link/backend/pkg/metrics"
)

const relayGemini37FlashModel = "gemini-3.7-flash"

// Channel priority follows 14-day production metrics (2026-10-18). Ordinary
// Gemini 3 Flash: OpenLux failed 3% with p50 9.5s, A6 failed 12% with p50
// 9.6s, Wanjie failed 10% with p50 24.3s. Precision: Wanjie Gemini 3.5 never
// failed (p50 17s), OpenLux 3.7 failed 9% (p50 15s), A6 3.7 failed 42% (A6
// was later found unreachable on its retired domain). Wanjie costs the most,
// so since 2026-11-04 it is the last resort in both families.
//
// 2026-12-02: OpenLux Gemini 3.6 stopped answering for a whole day while it
// still led ordinary photos, so the owner moved A6 to the front. The ordinary
// order now comes from ordinary_channel_order (default A6 first).
var balancedPrecisionPriority = []string{geminiOpenLuxUpstream, geminiA6Upstream, geminiPrimaryUpstream}

// isBalancedLastResort marks the channel that runs only after every other
// channel has failed, or for ordinary photos once the newest channel has stayed
// silent through lastResortSilence: it stays last in the order and never
// receives the ordinary hedge delay.
// It keys on the upstream, not the model, so an ordinary photo on the
// configured ordinary model keeps Wanjie's Gemini 3 Flash as its fallback.
func isBalancedLastResort(p channelPlan) bool {
	return p.upstream == geminiPrimaryUpstream
}

// Hedge delays sit near the leading channel's p75 latency, so roughly one call
// in four pays for a second channel. Vars so tests can shorten them.
var (
	balancedHedgeDelayOrdinary  = 15 * time.Second
	balancedHedgeDelayPrecision = 22 * time.Second
	balancedHedgeDelayMin       = 8 * time.Second
	balancedHedgeDelayMax       = 25 * time.Second
	// balancedLastResortSilence is how long the newest channel of an ordinary
	// photo may stay silent before Wanjie starts beside it. Over 7 days to
	// 2026-11-28, A6 Gemini 3.6 answered ordinary photos in ~19 s p50, 24% after
	// 25 s, and 9 calls stayed silent for the full 45 s. With backup-model plans
	// on both relays, waiting for every relay to finish would leave Wanjie no
	// room in the 3x45 s budget.
	balancedLastResortSilence = 25 * time.Second
)

// channelPrior is the 14-day production baseline (2026-10-18) used until a
// channel has enough recent samples: valid-response p50 and failure rate.
type channelPrior struct {
	latency     time.Duration
	failureRate float64
}

var (
	balancedOrdinaryPriors = map[string]channelPrior{
		geminiOpenLuxUpstream: {9500 * time.Millisecond, 0.03},
		geminiA6Upstream:      {9600 * time.Millisecond, 0.12},
		geminiPrimaryUpstream: {24300 * time.Millisecond, 0.10},
	}
	balancedPrecisionPriors = map[string]channelPrior{
		geminiPrimaryUpstream: {17100 * time.Millisecond, 0},
		geminiOpenLuxUpstream: {15100 * time.Millisecond, 0.09},
		geminiA6Upstream:      {11300 * time.Millisecond, 0.42},
	}
)

const (
	// balancedFailurePenalty approximates what a failed attempt costs: the wait
	// before switching plus the next channel's answer.
	balancedFailurePenalty       = 25 * time.Second
	balancedLatencyMinSample     = 3
	balancedHealthWindow         = 5 * time.Minute
	balancedHealthMinSamples     = 5
	balancedUnhealthyFailureRate = 0.2
	balancedAdaptiveMinSamples   = 20
)

const (
	// balancedDemoteWindow keeps a channel off the lead after a hard failure
	// until it answers again or this long has passed. Sample-based health
	// needs balancedHealthMinSamples in five minutes, which a few photos an
	// hour never reach.
	balancedDemoteWindow = 10 * time.Minute
	balancedMaxCooldown  = 15 * time.Minute
	// balancedSlowLead moves an ordinary channel back once its recent median
	// time to a valid answer passes this, even without failures.
	balancedSlowLead = 25 * time.Second
)

func validateBalancedFoodPayload(parsed map[string]any) error {
	if err := validateNonEmptyFoodAnalysisResult(parsed); err != nil {
		return err
	}
	for _, item := range toItems(parsed["items"]) {
		if firstNonNil(item["estimatedWeightGrams"], item["weight"], item["estimated_weight_g"]) == nil {
			return ErrEmptyFoodAnalysisResult
		}
	}
	return nil
}

// Planning can legitimately ask for clarification instead of estimating food.
// Estimation must contain named items with usable weights, not an arbitrary JSON
// wrapper around a provider retirement notice or coding-assistant introduction.
func validateBalancedPrecisionPayload(parsed map[string]any) error {
	status := stringFromAny(parsed["precisionStatus"])
	if status == "needs_user_input" || status == "needs_retake" {
		if len(anyListFromAny(parsed["questions"])) > 0 || len(anyListFromAny(parsed["retakeRequirements"])) > 0 || len(anyListFromAny(parsed["pendingRequirements"])) > 0 {
			return nil
		}
	}
	if status == "ready_for_estimate" {
		items := anyListFromAny(parsed["itemsToEstimate"])
		if len(items) > 0 {
			for _, item := range items {
				m := mapFromAny(item)
				if stringFromAny(firstNonNil(m["item_name"], m["name"])) == "" {
					return ErrEmptyFoodAnalysisResult
				}
			}
			return nil
		}
	}
	if item := mapFromAny(parsed["item"]); len(item) > 0 {
		return validateBalancedFoodPayload(map[string]any{"items": []any{item}})
	}
	return validateBalancedFoodPayload(parsed)
}

func (s *AnalyzeService) balancedVisionEnabled() bool {
	return s.visionChannels != nil && s.visionChannels.config.BalancedRoutingEnabled
}

func (s *AnalyzeService) balancedVisionApplies(ctx context.Context, model string) bool {
	if !s.balancedVisionEnabled() {
		return false
	}
	req, ok := ctx.Value(visionRequestKey{}).(*visionRequest)
	if !ok || !(isOrdinaryFoodImageMode(req.mode) || isPrecisionLikeExecutionMode(req.mode) || isGemini35ExecutionMode(req.mode)) {
		return false
	}
	return model == gemini3FlashModel || model == gemini35FlashModel || model == precisionGeminiFlashModel || model == relayGemini37FlashModel
}

// balancedVisionPlans lists every configured channel with its model mapping.
func (s *AnalyzeService) balancedVisionPlans(precision bool) []channelPlan {
	wModel, relayModel := gemini3FlashModel, gemini3FlashModel
	wClient, luxClient := s.ofoxAIClient, s.openLuxGemini3Client
	if precision {
		// 2026-11-04 paired precision eval on A6/OpenLux: Gemini 3.6 median weight
		// error 16.9% vs 3.5 20.0% vs 3.7 25.7%, all 62/62 completed except 3.7 61/62.
		wModel, relayModel = gemini35FlashModel, precisionGeminiFlashModel
		wClient, luxClient = s.gemini35Client, s.openLuxPrecisionGeminiClient
	}
	plans := []channelPlan{}
	for _, p := range []channelPlan{{client: wClient, upstream: geminiPrimaryUpstream, model: wModel}, {client: luxClient, upstream: geminiOpenLuxUpstream, model: relayModel}, {client: s.visionChannels.a6, upstream: geminiA6Upstream, model: relayModel}} {
		if p.client != nil {
			plans = append(plans, p)
		}
	}
	return plans
}

// ordinaryImageModel is the Gemini model ordinary photos use on the relay
// channels. On the weighed photos (2026-10-28) Gemini 3.6 Flash beat Gemini 3
// Flash in two harnesses: median weight error 31% to 25% scored on the weighed
// target, 29% to 15.5% through the smart flow on net weight (overstated, the
// labels are gross). It costs about 3-5s more p50 latency.
func (s *AnalyzeService) ordinaryImageModel() string {
	if s.visionChannels == nil || s.visionChannels.config.OrdinaryImageModel == "" {
		return gemini3FlashModel
	}
	return s.visionChannels.config.OrdinaryImageModel
}

// balancedImagePlans maps the channels for photo recognition. Ordinary photos
// run OpenLux and A6 on the configured model, then the same relays on the
// backup model, so one model going down on a relay does not fail the photo.
// Wanjie cannot serve Gemini 3.6/3.7: its last-resort attempts are Gemini 3.5
// (the precision key, which kept working when Gemini 3 returned 404 on
// 2026-12-01) and then Gemini 3 Flash.
func (s *AnalyzeService) balancedImagePlans(precision bool) []channelPlan {
	plans := s.balancedVisionPlans(precision)
	if precision {
		return plans
	}
	model := s.ordinaryImageModel()
	backup := s.visionChannels.config.OrdinaryBackupModel
	mapped := make([]channelPlan, 0, 2*len(plans)+1)
	backups := []channelPlan{}
	for _, p := range plans {
		if p.upstream == geminiPrimaryUpstream {
			if s.gemini35Client != nil {
				mapped = append(mapped, channelPlan{client: s.gemini35Client, upstream: geminiPrimaryUpstream, model: gemini35FlashModel})
				p.tier = 1
			}
			mapped = append(mapped, p)
			continue
		}
		p.model = model
		mapped = append(mapped, p)
		if backup != "" && backup != model {
			backups = append(backups, channelPlan{client: p.client, upstream: p.upstream, model: backup, tier: 1})
		}
	}
	return append(mapped, backups...)
}

// ordinaryPriority is the configured relay order with Wanjie last.
func (s *AnalyzeService) ordinaryPriority() []string {
	order := strings.Split(normalizeOrdinaryChannelOrder(s.visionChannels.config.OrdinaryChannelOrder), ",")
	return append(order, geminiPrimaryUpstream)
}

// balancedPrecisionCall reports whether a balanced call uses the precision
// channel family. Any model other than Gemini 3 Flash used to imply precision;
// an ordinary photo on the configured ordinary model now stays ordinary.
func (s *AnalyzeService) balancedPrecisionCall(ctx context.Context, primaryModel string, image bool) bool {
	if primaryModel == gemini3FlashModel {
		return false
	}
	if image && primaryModel == s.ordinaryImageModel() {
		if req, ok := ctx.Value(visionRequestKey{}).(*visionRequest); ok && isOrdinaryFoodImageMode(req.mode) {
			return false
		}
	}
	return true
}

// orderedBalancedPlans puts recently healthy channels first, so a channel that
// starts failing stops taking the lead at once and gets it back once it
// answers again. Within a group, the family's own model comes before the
// backup model. Precision then ranks by measured time to a valid answer;
// ordinary keeps the configured order unless a channel has turned slow.
func (s *AnalyzeService) orderedBalancedPlans(mode string, precision, image bool) []channelPlan {
	plans := s.balancedVisionPlans(precision)
	if image {
		plans = s.balancedImagePlans(precision)
	}
	priority := s.ordinaryPriority()
	if precision {
		priority = balancedPrecisionPriority
	}
	rank := func(upstream string) int {
		for index, candidate := range priority {
			if candidate == upstream {
				return index
			}
		}
		return len(priority)
	}
	priors := balancedOrdinaryPriors
	if precision {
		priors = balancedPrecisionPriors
	}
	type rankedPlan struct {
		plan          channelPlan
		healthy, slow bool
		score         time.Duration
	}
	now := time.Now()
	ranked := make([]rankedPlan, 0, len(plans))
	for _, p := range plans {
		key := channelKey(mode, p.upstream, p.model)
		score := s.visionChannels.expectedTimeToValid(key, priors[p.upstream], now)
		ranked = append(ranked, rankedPlan{plan: p, healthy: s.visionChannels.recentlyHealthy(key, now), slow: score > balancedSlowLead, score: score})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if lastA, lastB := isBalancedLastResort(a.plan), isBalancedLastResort(b.plan); lastA != lastB {
			return lastB
		}
		if a.healthy != b.healthy {
			return a.healthy
		}
		if a.plan.tier != b.plan.tier {
			return a.plan.tier < b.plan.tier
		}
		if precision {
			if a.score != b.score {
				return a.score < b.score
			}
		} else if a.slow != b.slow {
			return b.slow
		}
		return rank(a.plan.upstream) < rank(b.plan.upstream)
	})
	ordered := make([]channelPlan, len(ranked))
	for i, r := range ranked {
		ordered[i] = r.plan
	}
	return ordered
}

// expectedTimeToValid estimates how long the channel takes to deliver a usable
// answer: its recent latency plus failures weighted by the cost of switching.
// Attempts abandoned to a faster channel count with the time they had already
// spent, so a channel that turns slow without failing loses the lead within a
// few calls. Too few recent samples fall back to the production prior.
func (r *visionChannelRouter) expectedTimeToValid(key string, prior channelPrior, now time.Time) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	h := r.health[key]
	latencies := []time.Duration{}
	valid, failed := 0, 0
	if h != nil {
		for _, sample := range h.samples {
			if now.Sub(sample.at) >= balancedHealthWindow {
				continue
			}
			if sample.valid {
				valid++
				latencies = append(latencies, sample.duration)
			} else {
				failed++
			}
		}
		for _, sample := range h.abandoned {
			if now.Sub(sample.at) < balancedHealthWindow {
				latencies = append(latencies, sample.duration)
			}
		}
	}
	if len(latencies)+failed < balancedLatencyMinSample {
		return prior.latency + time.Duration(prior.failureRate*float64(balancedFailurePenalty))
	}
	latency := prior.latency
	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		latency = latencies[len(latencies)/2]
	}
	failureRate := 0.0
	if valid+failed > 0 {
		failureRate = float64(failed) / float64(valid+failed)
	}
	return latency + time.Duration(failureRate*float64(balancedFailurePenalty))
}

// recentlyHealthy reports whether a channel may lead: its circuit is closed, it
// has not hit a hard failure since its last answer within balancedDemoteWindow,
// and at most balancedUnhealthyFailureRate of its recent attempts failed.
func (r *visionChannelRouter) recentlyHealthy(key string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	h := r.health[key]
	if h == nil {
		return true
	}
	if now.Before(h.openUntil) {
		return false
	}
	if h.hardFailures > 0 && now.Sub(h.lastHardFailure) < balancedDemoteWindow {
		return false
	}
	total, failed := 0, 0
	for _, sample := range h.samples {
		if now.Sub(sample.at) >= balancedHealthWindow {
			continue
		}
		total++
		if !sample.valid {
			failed++
		}
	}
	return total < balancedHealthMinSamples || float64(failed)/float64(total) <= balancedUnhealthyFailureRate
}

// balancedHedgeDelayFor applies the configured ordinary-photo delay. On the 33
// weighed photos (2026-11-07) Gemini 3.6 on A6 answered in 7.1 s p50 against
// 18.8 s on OpenLux but missed the weight by 28% median against 19% (biased
// x1.21 against x0.97), with or without a high thinking level; a longer wait
// keeps more results on OpenLux at the cost of slower answers.
func (s *AnalyzeService) balancedHedgeDelayFor(key string, fallback time.Duration, precision, image bool, now time.Time) time.Duration {
	if seconds := s.visionChannels.config.OrdinaryHedgeSeconds; seconds > 0 && image && !precision {
		return time.Duration(seconds) * time.Second
	}
	return s.visionChannels.balancedHedgeDelay(key, fallback, now)
}

// lastResortSilence is how long the newest channel may stay silent before an
// ordinary photo also starts the last-resort channel; 0 keeps Wanjie waiting
// until every other channel has finished. Text and precision calls keep the
// old rule. A window at or past the response budget can never fire, so it is
// reported as off.
func (s *AnalyzeService) lastResortSilence(precision, image bool) time.Duration {
	if !image || precision {
		return 0
	}
	silence := balancedLastResortSilence
	if seconds := s.visionChannels.config.LastResortSilenceSeconds; seconds > 0 {
		silence = time.Duration(seconds) * time.Second
	}
	if silence >= time.Duration(s.visionChannels.config.ResponseWaitSeconds)*time.Second {
		return 0
	}
	return silence
}

// balancedHedgeDelay uses the channel's own recent p75 once enough valid samples
// exist, bounded so a slow period cannot push the hedge out indefinitely.
func (r *visionChannelRouter) balancedHedgeDelay(key string, fallback time.Duration, now time.Time) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	values := []time.Duration{}
	if h := r.health[key]; h != nil {
		for _, sample := range h.samples {
			if sample.valid && now.Sub(sample.at) < balancedHealthWindow {
				values = append(values, sample.duration)
			}
		}
	}
	if len(values) < balancedAdaptiveMinSamples {
		return fallback
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	delay := values[int(math.Ceil(float64(len(values))*0.75))-1]
	if delay < balancedHedgeDelayMin {
		return balancedHedgeDelayMin
	}
	if delay > balancedHedgeDelayMax {
		return balancedHedgeDelayMax
	}
	return delay
}

// selectBalancedVisionModel picks the channel that currently leads the priority
// order. The routing key no longer splits traffic evenly: an even split pinned a
// third of users to the slowest channel.
func (s *AnalyzeService) selectBalancedVisionModel(mode, _ string) string {
	precision := isPrecisionLikeExecutionMode(mode) || isGemini35ExecutionMode(mode)
	plans := s.orderedBalancedPlans(mode, precision, true)
	if len(plans) == 0 {
		if precision {
			return gemini35FlashModel
		}
		return gemini3FlashModel
	}
	// The route's model picks the plan family, so it must be the family's own
	// model even when a backup-model plan currently leads.
	for _, p := range plans {
		if p.tier == 0 && !isBalancedLastResort(p) {
			return geminiRouteName(p.model, p.upstream)
		}
	}
	return geminiRouteName(plans[0].model, plans[0].upstream)
}

// runBalancedGeminiVision starts the leading channel and hedges to the next one
// when the leader fails or exceeds its hedge delay. The first response that
// passes business validation wins and the others are cancelled. It never
// retries the same channel or downgrades to a domestic/Lite model.
func (s *AnalyzeService) runBalancedGeminiVision(ctx context.Context, stage, primaryUpstream, primaryModel, prompt string, imageURLs []string, temperature float64, validate func(map[string]any) error) (geminiVisionHedgeOutcome, error) {
	payloadCheck := validateBalancedFoodPayload
	if s.balancedPrecisionCall(ctx, primaryModel, len(imageURLs) > 0) {
		payloadCheck = validateBalancedPrecisionPayload
	}
	return s.runBalancedGeminiChannels(ctx, stage, primaryUpstream, primaryModel, prompt, imageURLs, temperature, validate, payloadCheck)
}

// runBalancedGeminiChannels is the shared channel scheduler. payloadCheck is the
// caller's shape gate applied after validate; text analysis passes nil because
// its validator already normalizes and checks the text result shape.
func (s *AnalyzeService) runBalancedGeminiChannels(ctx context.Context, stage, primaryUpstream, primaryModel, prompt string, imageURLs []string, temperature float64, validate, payloadCheck func(map[string]any) error) (geminiVisionHedgeOutcome, error) {
	r := s.visionChannels
	req, _ := ctx.Value(visionRequestKey{}).(*visionRequest)
	if req == nil {
		req = &visionRequest{mode: stage}
	}
	image := len(imageURLs) > 0
	precision := s.balancedPrecisionCall(ctx, primaryModel, image)
	fallbackDelay := balancedHedgeDelayOrdinary
	if precision {
		fallbackDelay = balancedHedgeDelayPrecision
	}
	plans := s.orderedBalancedPlans(req.mode, precision, image)
	lead, precisionLead := s.precisionOrdinaryLead(ctx, image)
	if precisionLead {
		plans = append([]channelPlan{lead}, plans...)
	}
	wait := time.Duration(r.config.ResponseWaitSeconds) * time.Second
	outcome := geminiVisionHedgeOutcome{upstream: primaryUpstream, model: primaryModel, primaryUpstream: primaryUpstream, primaryModel: primaryModel}
	hedgeCtx, cancelAll := context.WithCancel(ctx)
	defer cancelAll()
	results := make(chan channelResult, len(plans))
	next, pending, started := 0, 0, 0
	leadUpstream := ""
	var failures []error
	var lastLaunchAt time.Time
	silence := s.lastResortSilence(precision, image)
	// hardSeen: some attempt failed in a way that says a channel is down. Until
	// then a finished soft failure (no food found) is likely the photo, and the
	// backup-model plans would only repeat it at extra cost.
	hardSeen, ignoreCircuit := false, false
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	launch := func(reason string) bool {
		for next < len(plans) {
			p := plans[next]
			if p.tier > 0 && started > 0 && pending == 0 && !hardSeen {
				next++
				continue
			}
			// A channel still in flight may answer: wait for it before paying here,
			// unless the newest one has stayed silent through the silence window.
			if pending > 0 && isBalancedLastResort(p) {
				if silence <= 0 {
					return false
				}
				if remaining := silence - time.Since(lastLaunchAt); remaining > 0 {
					resetTimer(timer, remaining)
					return false
				}
				reason = "last_resort_silence"
			}
			next++
			key := channelKey(req.mode, p.upstream, p.model)
			if !r.acquire(key, time.Now()) && !ignoreCircuit {
				logVisionChannelSkip(ctx, req, stage, p.upstream, p.model, "circuit_open", false)
				continue
			}
			started++
			pending++
			lastLaunchAt = time.Now()
			if leadUpstream == "" {
				leadUpstream = p.upstream
				outcome.primaryUpstream, outcome.primaryModel = p.upstream, p.model
			}
			outcome.hedgeLaunched = started > 1
			logger.Info(ctx, "餐照渠道请求启动", slog.String("task_id", req.taskID), slog.String("execution_mode", req.mode),
				slog.String("stage", stage), slog.String("upstream", p.upstream), slog.String("model", p.model),
				slog.String("reason", reason), slog.Int("attempt", started), slog.Duration("response_wait", wait))
			callWait := wait
			delay := s.balancedHedgeDelayFor(key, fallbackDelay, precision, image, time.Now())
			if precisionLead && started == 1 {
				// The slower precision model keeps running after the hedge starts
				// the ordinary channels, so a late but valid answer still counts.
				delay = s.precisionOrdinaryHedge()
				callWait = 2 * delay
			}
			if silence > 0 && silence < delay && next < len(plans) && isBalancedLastResort(plans[next]) {
				// Only the last resort is left: wake for the silence window even
				// when the hedge delay is longer.
				delay = silence
			}
			go func() {
				results <- s.callBalancedVisionChannel(hedgeCtx, req, stage, p, key, callWait, prompt, imageURLs, temperature, validate, payloadCheck)
			}()
			resetTimer(timer, delay)
			return true
		}
		return false
	}
	if !launch("priority") && len(plans) > 0 {
		// Every circuit is open. A circuit only orders and skips channels; it
		// must not fail a photo outright, so try them in order anyway.
		next, ignoreCircuit = 0, true
		logger.Warn(ctx, "餐照渠道全部熔断，仍按顺序尝试", slog.String("task_id", req.taskID), slog.String("execution_mode", req.mode))
		launch("all_circuits_open")
	}
	if started == 0 {
		return outcome, fmt.Errorf("Gemini 所有已配置渠道处于熔断或不可用状态")
	}
	for {
		select {
		case result := <-results:
			pending--
			if result.err == nil {
				cancelAll()
				outcome.parsed, outcome.client, outcome.upstream, outcome.model = result.parsed, result.plan.client, result.plan.upstream, result.plan.model
				outcome.alternateWon = result.plan.upstream != primaryUpstream
				logger.Info(ctx, "餐照渠道返回业务有效结果", slog.String("task_id", req.taskID), slog.String("execution_mode", req.mode),
					slog.String("upstream", outcome.upstream), slog.String("model", outcome.model), slog.Int("channel_count", started), slog.Bool("hedge_launched", outcome.hedgeLaunched))
				return outcome, nil
			}
			failures = append(failures, result.err)
			hardSeen = hardSeen || isHardChannelFailure(result.err)
			if result.plan.upstream == leadUpstream {
				outcome.primaryError = result.err
			} else {
				outcome.alternateError = result.err
			}
			// Do not log upstream response bodies: they may echo private input.
			logger.Warn(ctx, "餐照渠道未返回有效结果，切换其他渠道", slog.String("task_id", req.taskID), slog.String("upstream", result.plan.upstream),
				slog.String("model", result.plan.model), slog.String("status", visionChannelStatus(result.err)))
			launch("invalid_or_failed")
			if pending == 0 {
				return outcome, fmt.Errorf("Gemini 三渠道未返回有效识别结果: %w", errors.Join(failures...))
			}
		case <-timer.C:
			launch("hedge_delay_elapsed")
		case <-ctx.Done():
			return outcome, fmt.Errorf("Gemini 渠道调度达到总截止时间: %w", errors.Join(append(failures, ctx.Err())...))
		}
	}
}

// callBalancedVisionChannel runs one attempt with its own response budget and
// records the outcome for circuit breaking, hedge timing and metrics.
func (s *AnalyzeService) callBalancedVisionChannel(ctx context.Context, req *visionRequest, stage string, p channelPlan, key string, wait time.Duration, prompt string, imageURLs []string, temperature float64, validate, payloadCheck func(map[string]any) error) channelResult {
	attemptCtx, cancel := context.WithTimeout(ctx, wait)
	if p.upstream == geminiPrimaryUpstream {
		// This attempt is Wanjie itself, after OpenLux and A6 were already tried.
		attemptCtx = llmrelay.WithDirect(attemptCtx)
	}
	defer cancel()
	u := &visionUsage{}
	attemptCtx = context.WithValue(attemptCtx, visionUsageKey{}, u)
	start := time.Now()
	parsed, err := newAnalyzeWithImagesTemperatureModelCall(p.client, prompt, imageURLs, temperature, p.model)(attemptCtx)
	if err == nil && validate != nil {
		err = validate(parsed)
	}
	if err == nil && payloadCheck != nil {
		err = payloadCheck(parsed)
	}
	// Reject a late completion, even if the HTTP client returned no error.
	if err == nil {
		err = attemptCtx.Err()
	}
	duration := time.Since(start)
	if s.visionChannels.record(key, duration, err, time.Now()) {
		logger.Warn(ctx, "餐照渠道已临时熔断", slog.String("upstream", p.upstream), slog.String("model", p.model), slog.String("execution_mode", req.mode))
	}
	status := visionChannelStatus(err)
	metrics.ObserveVisionChannel(ctx, req.mode, stage, p.upstream, p.model, status, false, duration, u.input, u.output)
	logger.Info(ctx, "餐照渠道请求完成", slog.String("task_id", req.taskID), slog.String("execution_mode", req.mode),
		slog.String("stage", stage), slog.String("upstream", p.upstream), slog.String("model", p.model), slog.String("status", status), slog.Bool("shadow", false),
		slog.Int64("duration_ms", duration.Milliseconds()), slog.Int("image_count", len(imageURLs)), slog.Int("prompt_bytes", len(prompt)),
		slog.Int64("input_tokens", u.input), slog.Int64("output_tokens", u.output), slog.Bool("usage_reported", u.reported))
	return channelResult{plan: p, parsed: parsed, err: err, duration: duration}
}

func resetTimer(timer *time.Timer, delay time.Duration) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(delay)
}
