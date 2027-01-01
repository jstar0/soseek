package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/fusion"
	"github.com/jstar0/soseek/internal/provider"
)

type execution struct {
	e                              *Engine
	run                            core.Run
	mu                             sync.Mutex
	sources                        []core.Source
	sourceIDs                      map[string]string
	contentSizes                   map[string]int
	readSources                    map[string]bool
	nextID                         int
	warnings, gaps                 []string
	routing                        []core.PlanStep
	queries                        []core.EvidenceQuery
	citations                      []core.Citation
	retrievalEvents                []core.RetrievalEvent
	excerpts                       []excerpt
	excerptBytes                   int
	cached                         []core.Attempt
	completedAttempts              []core.Attempt
	failures                       []core.Error
	used                           int64
	reserve                        int64
	calls, pages, chars, successes int
	errors                         int
	answer                         string
	raw                            json.RawMessage
	stop                           string
	halt                           bool
	finishRefused                  bool
	combined                       bool
	modelDown                      bool
	cited                          map[string]bool
	models                         []core.Channel
	modelWaits                     int
	pageChars                      int
}

func (e *Engine) Execute(ctx context.Context, run core.Run) core.Result {
	if run.Principal.ID == "" {
		run.Principal.ID = run.PrincipalID
	}
	if run.PrincipalID == "" {
		run.PrincipalID = run.Principal.ID
	}
	if run.Plan.Request.Operation == "" {
		plan, err := e.Plan(run.Request, run.Principal)
		if err != nil {
			return core.Result{SchemaVersion: core.SchemaVersion, RunID: run.ID, Status: "failed", Operation: run.Request.Operation, Results: []core.Source{}, Attempts: []core.Attempt{}, Warnings: []string{err.Error()}, StopReason: "invalid_request"}
		}
		run.Plan = plan
	}
	run.Request = run.Plan.Request
	if run.BudgetMicros <= 0 {
		run.BudgetMicros, _ = core.ParseUSD(run.Plan.BudgetUSD)
	}
	deadline := run.Deadline
	if deadline.IsZero() {
		deadline = time.Now().Add(time.Duration(run.Request.DeadlineSeconds) * time.Second)
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	go func() {
		watcher, watches := e.db.(interface {
			Watch(string) (<-chan struct{}, func())
		})
		for {
			var changed <-chan struct{}
			interval, forget := 200*time.Millisecond, func() {}
			if watches {
				interval = 2 * time.Second
				changed, forget = watcher.Watch(run.ID)
			}
			if e.db.Cancelled(ctx, run.ID) {
				forget()
				cancel()
				return
			}
			select {
			case <-done:
				forget()
				return
			case <-ctx.Done():
				forget()
				return
			case <-changed:
			case <-time.After(interval):
			}
			forget()
		}
	}()
	s := &execution{e: e, run: run, sourceIDs: map[string]string{}}
	_ = e.db.AddEvent(ctx, run.ID, "execution_started", map[string]any{"operation": run.Request.Operation, "mode": run.Request.Mode})
	req := run.Request
	if req.Operation == "answer" {
		if c, err := e.planner(run.Principal); err == nil {
			s.reserve, _ = costBound(c, "planner")
		}
	}
	switch req.Operation {
	case "search":
		s.search(ctx, req, "query-1", false)
	case "read":
		s.read(ctx, req.URL, req, "read-1")
	case "research", "answer":
		if req.Mode == "agent" {
			s.agent(ctx)
		} else {
			s.pipeline(ctx)
		}
	default:
		op := strings.SplitN(req.Operation, ".", 2)
		if len(op) != 2 {
			s.fail(core.E("unsupported_operation", "invalid native operation"))
		} else {
			cs, err := e.route(req, run.Principal, op[1], false)
			if err != nil {
				s.fail(err)
			} else {
				s.recordExclusions(ctx, req, op[1])
				out, actual, err, _ := s.callProvider(ctx, req, cs[0], core.Call{Operation: op[1], Query: req.Query, URL: req.URL, Limit: req.Limit, Input: req.Input, Options: optionsFor(req.Options, cs[0].Provider)}, "native", 0)
				if err != nil {
					s.fail(err)
				} else {
					s.ingest(out, actual, "native")
					s.answer = out.Answer
					s.raw = out.Raw
				}
			}
		}
	}
	if req.Operation == "answer" && ctx.Err() == nil && len(s.sources) > 0 && !s.halt && !s.modelDown && s.answer == "" {
		s.synthesize(ctx)
	}
	result := s.result(ctx)
	if ctx.Err() != nil {
		if e.db.Cancelled(context.Background(), run.ID) {
			result.Status = "cancelled"
			result.StopReason = "cancelled"
		} else if len(result.Results) > 0 {
			result.Status = "partial"
			result.StopReason = "deadline_exceeded"
		} else {
			result.Status = "failed"
			result.StopReason = "deadline_exceeded"
		}
		result.Warnings = append(result.Warnings, "Execution stopped; already sent requests may still be charged.")
	}
	if result.StopReason == "" {
		if result.Status == "failed" || (result.Status == "partial" && s.errors > 0) {
			result.StopReason = "execution_failed"
		} else {
			result.StopReason = "completed"
		}
	}
	persistCtx, persistCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer persistCancel()
	_ = e.db.Checkpoint(persistCtx, run.ID, result)
	return result
}

func (s *execution) result(ctx context.Context) core.Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit := s.run.Request.Limit
	if s.run.Request.Operation == "read" || strings.Contains(s.run.Request.Operation, ".") {
		limit = 0
	}
	question := ""
	if s.run.Request.Operation == "search" {
		question = s.run.Request.Query
	}
	sources := fusion.Rank(question, s.sources, limit, domainLimit(s.run.Request))
	if s.run.Request.Operation == "answer" || s.run.Request.Operation == "research" {
		sources = s.selectedSources()
	}
	sources = s.retainCitedSources(sources)
	if sources == nil {
		sources = []core.Source{}
	}
	r := core.Result{SchemaVersion: core.SchemaVersion, RunID: s.run.ID, Status: "succeeded", Operation: s.run.Request.Operation, Results: sources, Answer: s.answer, Routing: s.routing, Queries: s.queries, Citations: append([]core.Citation{}, s.citations...), RetrievalEvents: append([]core.RetrievalEvent{}, s.retrievalEvents...), Warnings: unique(s.warnings), Gaps: append([]string{}, s.gaps...), StopReason: s.stop, Raw: s.raw}
	// The model knew what had failed when it called its answer complete.
	complete := s.run.Request.Operation == "answer" && s.answer != "" && s.stop == "goal_completed"
	if s.errors > 0 && !complete {
		if len(sources) > 0 || s.raw != nil {
			r.Status = "partial"
		} else {
			r.Status = "failed"
		}
	}
	if len(s.gaps) > 0 || s.stop == "round_limit" || s.stop == "call_limit" || s.stop == "budget_exhausted" || s.stop == "no_progress" {
		if len(sources) > 0 {
			r.Status = "partial"
		} else {
			r.Status = "failed"
		}
	}
	if s.run.Request.Operation == "answer" && r.Answer == "" {
		if len(sources) > 0 {
			r.Status = "partial"
		} else {
			r.Status = "failed"
		}
		r.Warnings = append(r.Warnings, "No validated cited answer was produced.")
		if r.StopReason == "" || r.StopReason == "goal_completed" {
			r.StopReason = "no_answer"
		}
	}
	accountCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	attempts, err := s.e.db.Attempts(accountCtx, s.run.ID)
	if err != nil {
		r.Warnings = append(r.Warnings, "Attempt ledger could not be loaded; accounting is incomplete.")
		r.Status = "partial"
	}
	r.Attempts = append(attempts, s.cached...)
	if r.Attempts == nil {
		r.Attempts = []core.Attempt{}
	}
	r.OtherServices = s.e.otherServices(s.run, r.Attempts)
	for _, a := range r.Attempts {
		r.Usage.ReportedMicros += a.Usage.ReportedMicros
		r.Usage.EstimatedMicros += a.Usage.EstimatedMicros
		r.Usage.InputTokens += a.Usage.InputTokens
		r.Usage.OutputTokens += a.Usage.OutputTokens
		r.Usage.NativeCalls += a.Usage.NativeCalls
		r.Usage.Credits += a.Usage.Credits
		if !a.Cached && ((!a.Usage.CostKnown && a.Usage.EstimatedMicros == 0 && a.Usage.ReportedMicros == 0) || a.Status == "uncertain" || a.Status == "in_flight") {
			r.Usage.UnsettledAttempts++
			r.Usage.ReservedMicros += a.MaxMicros
		}
	}
	r.Usage.CostKnown = r.Usage.UnsettledAttempts == 0
	for _, source := range sources {
		if source.Truncated {
			r.Truncated = true
		}
	}
	return r
}

func unique(values []string) []string {
	out := []string{}
	for _, v := range values {
		if !has(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func (s *execution) call(ctx context.Context, c core.Channel, call core.Call, queryID string) (core.Output, error) {
	if err := ctx.Err(); err != nil {
		return core.Output{}, err
	}
	if s.e.db.Cancelled(ctx, s.run.ID) {
		return core.Output{}, context.Canceled
	}
	var boundErr error
	call, boundErr = s.e.boundedCall(c, call)
	if boundErr != nil {
		return core.Output{}, boundErr
	}
	if err := s.e.validateTargets(ctx, call, publicReader(c)); err != nil {
		return core.Output{}, err
	}
	if err := validateSensitiveFields(call.Options); err != nil {
		return core.Output{}, err
	}
	if err := validateSensitiveFields(call.Input); err != nil {
		return core.Output{}, err
	}
	if v, ok := s.e.up.(interface {
		Validate(core.Channel, core.Call) error
	}); ok {
		if err := v.Validate(c, call); err != nil {
			return core.Output{}, err
		}
	}
	cacheKey := s.cacheKey(c, call)
	cacheable := (call.Operation == "search" || call.Operation == "read") && c.Keeps()
	if cacheable && !s.run.Request.Fresh && s.e.cfg.Limits.CacheSeconds > 0 {
		if out, err := s.e.db.CacheGet(ctx, s.run.PrincipalID, cacheKey); err == nil && out != nil {
			s.mu.Lock()
			s.cached = append(s.cached, core.Attempt{ID: fmt.Sprintf("cache-%d", len(s.cached)+1), RunID: s.run.ID, Provider: c.Provider, Channel: c.ID, Operation: call.Operation, Status: "succeeded", Cached: true, StartedAt: time.Now(), Usage: core.Usage{CostKnown: true}})
			s.successes++
			hit := s.cached[len(s.cached)-1]
			s.mu.Unlock()
			s.note(ctx, func(a *action) { a.cached = append(a.cached, hit) })
			return *out, nil
		}
	}
	nativeBound := 0
	if c.Provider == "grok" && call.Operation == "search" {
		for _, m := range []map[string]any{call.Input, call.Options} {
			if v, ok := m["max_tool_calls"]; ok {
				switch n := v.(type) {
				case int:
					nativeBound = n
				case float64:
					nativeBound = int(n)
				}
			}
		}
	}
	a, release, err := s.begin(ctx, c, call.Operation, nativeBound)
	if err != nil {
		return core.Output{}, err
	}
	defer release()
	call.Progress = func(kind string, data any) error {
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return s.e.db.AddEvent(persistCtx, s.run.ID, kind, map[string]any{"attempt_id": a.ID, "provider": c.Provider, "channel": c.ID, "detail": data})
	}
	callCtx, cancel := channelContext(ctx, c)
	defer cancel()
	out, callErr := s.e.up.Call(callCtx, c, call)
	a = s.end(a, out.Usage, callErr, c)
	s.note(ctx, func(did *action) { did.attempts = append(did.attempts, a) })
	if out.Usage.NativeCalls > 0 {
		s.mu.Lock()
		s.calls += int(out.Usage.NativeCalls) - nativeBound
		declared := 0
		for _, m := range []map[string]any{call.Input, call.Options} {
			if v, ok := m["max_tool_calls"]; ok {
				switch n := v.(type) {
				case int:
					declared = n
				case float64:
					declared = int(n)
				}
			}
		}
		// Some models search more often than asked. That does no harm while the
		// cost is known: end stops the task when it passes the reserved ceiling.
		over := (declared > 0 && out.Usage.NativeCalls > int64(declared)) || s.calls > s.e.cfg.Limits.MaxCalls
		if over && out.Usage.CostKnown {
			s.warnings = append(s.warnings, fmt.Sprintf("%s searched %d times in one request; %d were asked for.", c.Provider, out.Usage.NativeCalls, declared))
		} else if over {
			s.halt = true
			s.errors++
			s.stop = "upstream_limit_exceeded"
			s.gaps = append(s.gaps, "Upstream reported native tool usage above the declared envelope; all subsequent upstream calls were stopped.")
			s.warnings = append(s.warnings, "The upstream exceeded its requested tool limit. Actual usage is retained; the local budget cannot undo charges already incurred.")
		}
		s.mu.Unlock()
	}
	if callErr == nil {
		s.mu.Lock()
		s.successes++
		s.mu.Unlock()
		if cacheable && s.e.cfg.Limits.CacheSeconds > 0 {
			cached := out
			cached.Usage = core.Usage{CostKnown: true}
			cached.Raw = nil
			_ = s.e.db.CachePut(ctx, s.run.PrincipalID, cacheKey, cached, time.Duration(s.e.cfg.Limits.CacheSeconds)*time.Second)
		}
	}
	return out, callErr
}
func (s *execution) begin(ctx context.Context, c core.Channel, op string, nativeBound int) (core.Attempt, func(), error) {
	bound, err := costBound(c, op)
	if err != nil {
		return core.Attempt{}, nil, err
	}
	s.mu.Lock()
	if s.halt {
		s.mu.Unlock()
		return core.Attempt{}, nil, core.E("upstream_limit_exceeded", "further calls stopped after upstream exceeded its declared envelope")
	}
	if op != "planner" && s.calls+1+nativeBound > s.e.cfg.Limits.MaxCalls {
		s.mu.Unlock()
		return core.Attempt{}, nil, core.E("call_limit", "maximum upstream tool calls reached")
	}
	if s.used+bound+s.reserve > s.run.BudgetMicros {
		s.mu.Unlock()
		return core.Attempt{}, nil, core.E("budget_exhausted", "declared call ceiling and reserved answer cost exceed remaining budget")
	}
	s.used += bound
	if op != "planner" {
		s.calls += 1 + nativeBound
	}
	s.mu.Unlock()
	rollback := func() {
		s.mu.Lock()
		s.used -= bound
		if op != "planner" {
			s.calls -= 1 + nativeBound
		}
		s.mu.Unlock()
	}
	release, err := s.e.acquire(ctx, c)
	if err != nil {
		rollback()
		return core.Attempt{}, nil, err
	}
	a := core.Attempt{RunID: s.run.ID, Provider: c.Provider, Channel: c.ID, Operation: op, Status: "in_flight", MaxMicros: bound, StartedAt: time.Now()}
	a, err = s.e.db.BeginAttempt(ctx, s.run.ID, a)
	if err != nil {
		release()
		rollback()
		return a, nil, err
	}
	s.mu.Lock()
	s.routing = append(s.routing, step(c, op, "executed within declared capability and budget"))
	s.mu.Unlock()
	_ = s.e.db.AddEvent(ctx, s.run.ID, "attempt_started", map[string]any{"attempt_id": a.ID, "provider": c.Provider, "channel": c.ID, "operation": op})
	return a, release, nil
}
func (s *execution) end(a core.Attempt, usage core.Usage, err error, c core.Channel) core.Attempt {
	now := time.Now()
	a.FinishedAt = &now
	if err == nil && !usage.CostKnown && usage.ReportedMicros == 0 && usage.EstimatedMicros == 0 {
		usage.EstimatedMicros = estimate(c.Prices, usage)
		if usage.EstimatedMicros == 0 && usage.CreditsKnown && c.Prices != nil && c.Prices.Credit > 0 {
			usage.CostKnown = true // the service reported that this call was free
		}
	}
	a.Usage = usage
	a.Status = "succeeded"
	if err != nil {
		a.Error = asError(err)
		a.Status = "failed"
		if a.Operation == "planner" && gatewayRefused(a.Error) {
			a.Error.Uncertain = false
			usage = core.Usage{CostKnown: true}
			a.Usage = usage
		}
		if a.Error.Uncertain || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			a.Status = "uncertain"
			a.Error.Uncertain = true
		}
		s.e.cool(c, a.Error)
		if a.Operation != "planner" && refused(a.Error) {
			a.Usage = core.Usage{CostKnown: true}
			usage = a.Usage
		}
		if a.Error.Code == "upstream_unavailable" && !a.Error.Uncertain && a.Error.Retryable {
			a.Usage = core.Usage{CostKnown: true}
			usage = a.Usage
		}
		switch a.Error.Code {
		case "invalid_input", "unsupported_operation", "credential_error", "configuration_error":
			a.Usage = core.Usage{CostKnown: true}
			usage = a.Usage
		}
	}
	if (usage.CostKnown || usage.ReportedMicros > 0 || usage.EstimatedMicros > 0) && a.Status != "uncertain" {
		charged := usage.ReportedMicros + usage.EstimatedMicros
		s.mu.Lock()
		s.used += charged - a.MaxMicros
		if charged > a.MaxMicros {
			s.halt = true
			s.errors++
			s.stop = "cost_ceiling_exceeded"
			s.gaps = append(s.gaps, "Upstream usage exceeded the administrator-declared cost ceiling; no subsequent upstream calls are permitted.")
			s.warnings = append(s.warnings, "The configured cost ceiling was not a valid bound for this request; actual reported usage has been retained.")
		}
		s.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.e.db.EndAttempt(ctx, a); err != nil {
		s.mu.Lock()
		s.warnings = append(s.warnings, "Attempt settlement could not be persisted; its reservation remains uncertain.")
		s.errors++
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.completedAttempts = append(s.completedAttempts, a)
	s.mu.Unlock()
	_ = s.e.db.AddEvent(ctx, s.run.ID, "attempt_finished", map[string]any{"attempt_id": a.ID, "status": a.Status, "operation": a.Operation})
	return a
}

// estimate prices reported credits or tokens at the administrator's declared
// rates. Zero means nothing usable was reported; the attempt then settles at its
// ceiling. A price per million tokens in USD equals micro-USD per token.
func estimate(p *core.Prices, u core.Usage) int64 {
	if p == nil {
		return 0
	}
	micros := u.Credits*p.Credit*1e6 + float64(u.InputTokens)*p.InputPerMillion + float64(u.OutputTokens)*p.OutputPerMillion
	return int64(math.Ceil(micros))
}
func (s *execution) cacheKey(c core.Channel, call core.Call) string {
	data, _ := json.Marshal(struct {
		Revision, Channel, Provider, Profile string
		Operation, Query, URL                string
		Limit                                int
		Options, Input                       map[string]any
	}{s.e.cfg.Revision, c.ID, c.Provider, s.run.Request.Profile, call.Operation, call.Query, call.URL, call.Limit, call.Options, call.Input})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func channelContext(ctx context.Context, c core.Channel) (context.Context, context.CancelFunc) {
	if c.TimeoutSeconds > 0 {
		return context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
	}
	return context.WithCancel(ctx)
}
func asError(err error) *core.Error {
	var ce *core.Error
	if errors.As(err, &ce) {
		copy := *ce
		return &copy
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &core.Error{Code: "upstream_timeout", Message: "upstream deadline exceeded", Uncertain: true}
	}
	if errors.Is(err, context.Canceled) {
		return &core.Error{Code: "cancelled", Message: "execution cancelled", Uncertain: true}
	}
	return core.E("execution_error", "operation failed")
}
func (s *execution) fail(err error) {
	if err == nil {
		return
	}
	ce := asError(err)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errors++
	s.failures = append(s.failures, *ce)
	s.warnings = append(s.warnings, ce.Error())
	if ce.Code == "budget_exhausted" || ce.Code == "call_limit" {
		s.stop = ce.Code
	}
}

// searchChars limits the page text that the search results of one task bring along.
const searchChars = 60_000

func (s *execution) ingest(out core.Output, c core.Channel, qid string) {
	s.store(out, c, qid, false)
}

// store keeps sources and their text. Text that came with search results shares
// one limit. Every page that was read has the limit for itself, because a long
// page would otherwise leave the pages read after it empty.
func (s *execution) store(out core.Output, c core.Channel, qid string, page bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.contentSizes == nil {
		s.contentSizes = map[string]int{}
	}
	// Native citation sources can be absent from a provider's ranked source
	// list. Keep them as unranked evidence rather than inventing SERP positions.
	known := map[string]bool{}
	for _, source := range out.Sources {
		known[fusion.Key(source.URL)] = true
	}
	for _, citation := range out.Citations {
		if citation.URL == "" {
			continue
		}
		key := fusion.Key(citation.URL)
		if !known[key] {
			out.Sources = append(out.Sources, core.Source{URL: citation.URL, Title: citation.Title, Occurrences: []core.Occurrence{{Provider: c.Provider, Channel: c.ID, QueryID: qid}}})
			known[key] = true
		}
	}
	for i, source := range out.Sources {
		source.Occurrences = append([]core.Occurrence{}, source.Occurrences...)
		source.FoundBy = append([]string{}, source.FoundBy...)
		if source.URL == "" {
			continue
		}
		key := fusion.Key(source.URL)
		id := s.sourceIDs[key]
		if id == "" {
			s.nextID++
			id = fmt.Sprintf("S%d", s.nextID)
			s.sourceIDs[key] = id
		}
		source.ID = id
		if len(source.Occurrences) == 0 {
			rank := i + 1
			if c.Provider == "grok" || s.run.Request.Operation == "read" {
				rank = 0
			}
			source.Occurrences = []core.Occurrence{{Provider: c.Provider, Channel: c.ID, QueryID: qid, Rank: rank}}
		} else {
			for j := range source.Occurrences {
				if source.Occurrences[j].Provider == "" {
					source.Occurrences[j].Provider = c.Provider
				}
				if source.Occurrences[j].Channel == "" {
					source.Occurrences[j].Channel = c.ID
				}
				source.Occurrences[j].QueryID = qid
			}
		}
		if !has(source.FoundBy, c.Provider) {
			source.FoundBy = append(source.FoundBy, c.Provider)
		}
		existingSize := s.contentSizes[key]
		// Search results can carry whole pages that nobody asked to read.
		available := existingSize + max(0, min(s.e.cfg.Limits.MaxChars, searchChars)-(s.chars-s.pageChars))
		if page {
			available = max(existingSize, s.e.cfg.Limits.MaxChars)
		}
		if len(source.Content) > available {
			if available < 0 {
				available = 0
			}
			source.Content = source.Content[:available]
			for !utf8.ValidString(source.Content) && len(source.Content) > 0 {
				source.Content = source.Content[:len(source.Content)-1]
			}
			source.Truncated = true
		}
		if len(source.Content) > existingSize {
			s.chars += len(source.Content) - existingSize
			if page {
				s.pageChars += len(source.Content) - existingSize
			}
			s.contentSizes[key] = len(source.Content)
		}
		if source.Content != "" && source.FetchedAt.IsZero() {
			source.FetchedAt = time.Now().UTC()
		}
		s.sources = append(s.sources, source)
	}
	for _, citation := range out.Citations {
		if citation.URL == "" {
			continue
		}
		citation.SourceID = s.sourceIDs[fusion.Key(citation.URL)]
		if citation.AnswerText == "" {
			citation.AnswerText = out.Answer
		}
		duplicate := false
		for _, existing := range s.citations {
			if sameCitation(existing, citation) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			s.citations = append(s.citations, citation)
		}
	}
	s.retrievalEvents = append(s.retrievalEvents, out.RetrievalEvents...)
	s.warnings = append(s.warnings, out.Warnings...)
}

func sameCitation(a, b core.Citation) bool {
	indexEqual := func(x, y *int) bool {
		if x == nil || y == nil {
			return x == nil && y == nil
		}
		return *x == *y
	}
	return a.SourceID == b.SourceID && a.URL == b.URL && a.Title == b.Title && a.AnswerText == b.AnswerText && a.OffsetUnit == b.OffsetUnit && indexEqual(a.StartIndex, b.StartIndex) && indexEqual(a.EndIndex, b.EndIndex)
}

func (s *execution) search(ctx context.Context, req core.Request, qid string, broad bool) []core.Source {
	s.recordExclusions(ctx, req, "search")
	cs, err := s.e.route(req, s.run.Principal, "search", broad)
	if err != nil {
		s.failed(ctx, err)
		return nil
	}
	parallel := broad || combines(req)
	// The record names the services that received the query, not those that
	// stood by in case the first one failed.
	providers := []string{}
	if parallel {
		for _, c := range cs {
			providers = append(providers, c.Provider)
		}
	}
	s.mu.Lock()
	record := len(s.queries)
	s.queries = append(s.queries, core.EvidenceQuery{ID: qid, Query: req.Query, Providers: providers})
	s.mu.Unlock()
	var resultMu sync.Mutex
	var found []core.Source
	invoke := func(ctx context.Context, c core.Channel, maxAttempts int) (error, int) {
		limit := req.Limit
		if parallel {
			limit = min(limit, 8)
		} else {
			s.mu.Lock()
			if asked := &s.queries[record]; !has(asked.Providers, c.Provider) {
				asked.Providers = append(asked.Providers, c.Provider)
			}
			s.mu.Unlock()
		}
		call := provider.StandardSearchCall(c, core.Call{Operation: "search", Query: req.Query, Limit: limit, Options: optionsFor(req.Options, c.Provider)})
		out, actual, err, attempts := s.callProvider(ctx, req, c, call, qid, maxAttempts)
		if err != nil {
			return err, attempts
		}
		s.ingest(out, actual, qid)
		resultMu.Lock()
		found = append(found, out.Sources...)
		resultMu.Unlock()
		if len(cs) == 1 && out.Answer != "" && s.run.Request.Operation == "search" {
			s.mu.Lock()
			s.answer = out.Answer
			s.raw = out.Raw
			s.mu.Unlock()
		}
		return nil, attempts
	}
	if parallel {
		var wg sync.WaitGroup
		failures := make([]error, len(cs))
		// One service that hangs must not hold back what the others found. A
		// search by a model is slow without being stuck, so it is waited for.
		others, giveUp := context.WithCancel(ctx)
		defer giveUp()
		var first sync.Once
		for i, c := range cs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				turn := others
				if provider.CanPlan(c.Provider) {
					turn = ctx
				}
				if failures[i] = s.busy(turn, c, len(cs) > 1); failures[i] == nil {
					failures[i], _ = invoke(turn, c, 0)
				}
				if failures[i] == nil && turn == others {
					first.Do(func() { time.AfterFunc(s.e.patience, giveUp) })
				} else if failures[i] != nil && turn == others && others.Err() != nil && ctx.Err() == nil && asError(failures[i]).Uncertain {
					failures[i] = &core.Error{Code: "upstream_timeout", Message: fmt.Sprintf("no answer within %d seconds after another service had answered", int(s.e.patience.Seconds())), Uncertain: true}
				}
			}()
		}
		wg.Wait()
		// An answer does not depend on one of several services, and "all" means
		// those that can take part. In a search with named services, they are the
		// result, so a missing one makes it incomplete.
		covered := len(found) > 0 && (s.run.Request.Operation == "answer" || len(req.Providers) == 0)
		for i, err := range failures {
			if err == nil {
				continue
			}
			if covered && anotherServiceMayAnswer(asError(err)) {
				s.warn(ctx, cs[i].Provider+" did not take part: "+asError(err).Error())
			} else {
				s.failed(ctx, err)
			}
		}
	} else {
		s.firstAnswer(ctx, cs, 2, invoke)
	}
	return found
}

// firstAnswer asks one service after the other until one succeeds, with at most
// so many attempts in total (0 is no limit), not counting refusals. What the
// earlier ones reported then stays a warning, because nothing is missing from the
// result. Without a success every failure counts.
func (s *execution) firstAnswer(ctx context.Context, cs []core.Channel, limit int, ask func(context.Context, core.Channel, int) (error, int)) {
	left := limit
	var failures []error
	answered := func() {
		for _, failure := range failures {
			s.warn(ctx, asError(failure).Error())
		}
	}
	for i, c := range cs {
		more := i < len(cs)-1
		err := s.busy(ctx, c, more)
		if err == nil {
			turn, cancel := ctx, context.CancelFunc(func() {})
			if deadline, ok := ctx.Deadline(); ok && more && c.Provider != "grok" {
				// Leave the next service enough time. A search by a model is
				// slow without being stuck, so it may use all of it.
				turn, cancel = context.WithTimeout(ctx, time.Until(deadline)*2/3)
			}
			var attempts int
			err, attempts = ask(turn, c, left)
			left -= attempts
			cancel()
		}
		if err == nil {
			answered()
			return
		}
		failures = append(failures, err)
		if ctx.Err() != nil || (limit > 0 && left <= 0) || !anotherServiceMayAnswer(asError(err)) {
			break
		}
	}
	// Searches sent at the same moment can meet a limit that ends in a second.
	for i, failure := range failures {
		e := asError(failure)
		if !refused(e) || e.RetryAfterSeconds <= 0 || e.RetryAfterSeconds > int(briefWait.Seconds()) {
			continue
		}
		if ctx.Err() == nil && (limit == 0 || left > 0) {
			err, _ := ask(ctx, cs[i], 1)
			if err == nil {
				answered()
				return
			}
			failures[i] = err
		}
		break
	}
	for _, failure := range failures {
		s.failed(ctx, failure)
	}
}

// busy reports a service whose requests for this minute are used up, if waiting
// for the next one would take longer than asking another service.
func (s *execution) busy(ctx context.Context, c core.Channel, alternative bool) error {
	wait := s.e.queued(c)
	deadline, limited := ctx.Deadline()
	if wait > 0 && ((alternative && wait > 2*time.Second) || (limited && wait >= time.Until(deadline))) {
		return serviceBusy(c, wait)
	}
	return nil
}

// refused reports that a service turned a request down without doing the work,
// so nothing was charged.
func refused(e *core.Error) bool {
	switch e.Code {
	case "upstream_authentication", "upstream_quota", "upstream_forbidden", "upstream_rate_limited", "quota_cooling_down", "credential_quarantined", "service_busy":
		return !e.Uncertain
	}
	return false
}

// anotherServiceMayAnswer reports a failure that belongs to one service. If it
// may have been charged, its cost stays reserved and the next request counts on
// top, within the same limits.
func anotherServiceMayAnswer(e *core.Error) bool {
	switch e.Code {
	case "upstream_unavailable", "upstream_error", "upstream_timeout", "upstream_read_error", "upstream_response_too_large", "upstream_protocol_error", "upstream_operation_failed", "upstream_invalid_request", "credential_error":
		return true
	}
	return refused(e) || fallbackAllowed(e)
}

func fallbackAllowed(e *core.Error) bool {
	return e.Retryable && !e.Uncertain && e.RetryAfterSeconds == 0 && e.Code != "rate_limited" && e.Code != "upstream_rate_limited" && e.Code != "http_429" && e.Code != "unauthorized" && e.Code != "forbidden" && e.Code != "quota_exceeded"
}

func (s *execution) read(ctx context.Context, raw string, req core.Request, qid string) {
	req.URL = raw
	s.recordExclusions(ctx, req, "read")
	s.mu.Lock()
	if s.pages >= min(s.e.cfg.Limits.MaxPages, 6) {
		s.mu.Unlock()
		s.failed(ctx, core.E("page_limit", "maximum pages reached"))
		return
	}
	s.pages++
	s.mu.Unlock()
	cs, err := s.e.route(req, s.run.Principal, "read", false)
	if err != nil {
		s.failed(ctx, err)
		return
	}
	var out core.Output
	var actual core.Channel
	answered := false
	limit := 2
	if len(cs) == 1 {
		limit = 0 // only its own channels are left to try
	}
	s.firstAnswer(ctx, cs, limit, func(ctx context.Context, c core.Channel, maxAttempts int) (error, int) {
		result, used, err, attempts := s.callProvider(ctx, req, c, core.Call{Operation: "read", URL: raw, Options: optionsFor(req.Options, c.Provider)}, qid, maxAttempts)
		if err == nil {
			out, actual, answered = result, used, true
		}
		return err, attempts
	})
	if !answered {
		return
	}
	for i := range out.Sources {
		if out.Sources[i].URL == "" {
			out.Sources[i].URL = raw
		}
		if len(out.Sources[i].Occurrences) == 0 {
			out.Sources[i].Occurrences = []core.Occurrence{{Provider: actual.Provider, Channel: actual.ID, QueryID: qid}}
		}
	}
	s.store(out, actual, qid, true)
	s.mu.Lock()
	if s.readSources == nil {
		s.readSources = map[string]bool{}
	}
	for _, source := range out.Sources {
		if id := s.sourceIDs[fusion.Key(source.URL)]; id != "" {
			s.readSources[id] = true
		}
	}
	s.mu.Unlock()
}
func (s *execution) pipeline(ctx context.Context) {
	req := s.run.Request
	s.search(ctx, req, "query-1", req.Provider == "" && len(req.Providers) == 0)
	selected := fusion.Merge(s.sources, min(s.e.cfg.Limits.MaxPages, 6), domainLimit(req))
	for _, source := range selected {
		if ctx.Err() != nil {
			break
		}
		s.read(ctx, source.URL, core.Request{}, "read-"+source.ID)
		s.checkpoint(ctx)
	}
	if len(selected) == 0 {
		s.mu.Lock()
		s.gaps = append(s.gaps, "No sources were found to read.")
		s.mu.Unlock()
	}
}
func (s *execution) checkpoint(ctx context.Context) {
	r := s.result(ctx)
	_ = s.e.db.Checkpoint(ctx, s.run.ID, r)
}
func optionsFor(options map[string]any, provider string) map[string]any {
	out := map[string]any{}
	for k, v := range options {
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			out[k] = v
		} else if parts[0] == provider {
			out[parts[1]] = v
		}
	}
	return out
}
func domainLimit(req core.Request) int {
	for k := range req.Options {
		l := strings.ToLower(strings.ReplaceAll(k, "_", ""))
		if strings.HasSuffix(l, "includedomains") || strings.HasSuffix(l, "alloweddomains") {
			return 0
		}
	}
	if req.Operation == "read" {
		return 0
	}
	return 2
}
