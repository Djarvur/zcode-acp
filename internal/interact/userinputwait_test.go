package interact_test

// The human-wait observer contract (quick task 261128-sux, Task 2): the
// Responder reports a user-input wait ONCE per primary ask —
// (session, requestId, true) before the asker runs and (session, requestId,
// false) after the dispatch returns, whatever its outcome — and a joined
// re-announce reports nothing. At the inert scaffolding the observer records
// nothing, so the primary-span assertions fail with zero recorded calls.

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Djarvur/zcode-acp/internal/acpport"
	"github.com/Djarvur/zcode-acp/internal/interact"
	"github.com/Djarvur/zcode-acp/internal/zcode"
)

// waitDeclineSession is the decline arms' shared session id (goconst: the
// repeated literal extracts to one source).
const waitDeclineSession = "sess-d"

// waitCall is one observer delivery: the ask's session id, its requestId and
// the wait transition.
type waitCall struct {
	sessionID string
	requestID string
	waiting   bool
}

// waitRecorder is the mutex-guarded observer sink: it appends every delivery
// and signals the onset channel on the first waiting-true call.
type waitRecorder struct {
	mu    sync.Mutex
	calls []waitCall
	onset chan struct{}
}

// newWaitRecorder builds an empty recorder with a capacity-1 onset channel.
func newWaitRecorder() *waitRecorder {
	return &waitRecorder{onset: make(chan struct{}, 1)}
}

// observe implements the UserInputWaitObserver signature.
func (w *waitRecorder) observe(sessionID, requestID string, waiting bool) {
	w.mu.Lock()
	w.calls = append(w.calls, waitCall{sessionID: sessionID, requestID: requestID, waiting: waiting})
	w.mu.Unlock()

	if waiting {
		select {
		case w.onset <- struct{}{}:
		default:
		}
	}
}

// snapshot returns the recorded calls in arrival order.
func (w *waitRecorder) snapshot() []waitCall {
	w.mu.Lock()
	defer w.mu.Unlock()

	return slices.Clone(w.calls)
}

// waitOnset blocks until the first waiting-true delivery, failing cleanly
// when none arrives — the inert-scaffolding RED shape (zero recorded calls).
func (w *waitRecorder) waitOnset(t *testing.T) {
	t.Helper()

	select {
	case <-w.onset:
	case <-time.After(2 * time.Second):
		t.Fatalf("the observer reported no wait onset (%d recorded calls)", len(w.snapshot()))
	}
}

// userInputWaitEnv builds one requestUserInput envelope over the given wire
// id and params.
func userInputWaitEnv(id string, params json.RawMessage) zcode.Envelope {
	return zcode.Envelope{
		ID:     &zcode.ID{Str: id},
		Method: interact.MethodRequestUserInput,
		Params: params,
	}
}

// primaryServe carries one Serve outcome across a goroutine boundary.
type primaryServe struct {
	res     any
	werr    *zcode.WireError
	handled bool
}

// serveUserInputAsync runs one Serve call on a goroutine and reports the
// outcome on the returned channel.
func serveUserInputAsync(
	ctx context.Context, r *interact.Responder, id string, params json.RawMessage,
) <-chan primaryServe {
	done := make(chan primaryServe, 1)

	go func() {
		res, werr, handled := r.Serve(ctx, userInputWaitEnv(id, params))
		done <- primaryServe{res: res, werr: werr, handled: handled}
	}()

	return done
}

// assertOnsetCall checks the single onset delivery: the session id, the
// requestId and waiting true.
func assertOnsetCall(t *testing.T, calls []waitCall, session, request string) {
	t.Helper()

	if len(calls) != 1 {
		t.Fatalf("recorded calls = %d, want exactly 1 (the onset only)", len(calls))
	}

	if calls[0].sessionID != session || calls[0].requestID != request || !calls[0].waiting {
		t.Fatalf("onset call = %+v, want {%s %s waiting}", calls[0], session, request)
	}
}

// assertWaitPair checks the completed span: exactly one true then one false
// for the same session and request.
func assertWaitPair(t *testing.T, calls []waitCall, session, request string) {
	t.Helper()

	if len(calls) != 2 {
		t.Fatalf("recorded calls = %d, want exactly the pair", len(calls))
	}

	if !calls[0].waiting || calls[1].waiting {
		t.Fatalf("recorded pair = [%+v %+v], want true then false", calls[0], calls[1])
	}

	if calls[0].sessionID != session || calls[1].sessionID != session ||
		calls[0].requestID != request || calls[1].requestID != request {
		t.Fatalf("recorded pair identities = [%+v %+v], want session %q request %q",
			calls[0], calls[1], session, request)
	}
}

// TestUserInputWaitObserverSpansThePrimaryAsk locks the observer pair: the
// primary ask's span is exactly one true then one false for the same session
// and request, and a joined re-announce adds nothing.
func TestUserInputWaitObserverSpansThePrimaryAsk(t *testing.T) {
	rec := newWaitRecorder()

	release := make(chan struct{})

	asker := func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
		<-release

		return acpport.UserInputOutcome{Action: "accept", Answers: map[string]string{"Which phase?": "Verify 1"}}, nil
	}

	r := interact.NewResponder(
		interact.WithUserInputAsker(asker),
		interact.WithUserInputWaitObserver(rec.observe),
	)

	params := json.RawMessage(`{"requestId":"req-1","sessionId":"sess-1","prompt":"Pick one",` +
		`"questions":[{"question":"Which phase?","header":"Phase",` +
		`"options":[{"value":"Verify 1","label":"Verify 1"}],"multiSelect":false}]}`)

	primaryCtx, primaryCancel := context.WithCancel(context.Background())
	defer primaryCancel()

	primaryDone := serveUserInputAsync(primaryCtx, r, "s-primary", params)

	rec.waitOnset(t)
	assertOnsetCall(t, rec.snapshot(), "sess-1", "req-1")

	// The joined re-announce: same requestId, new wire id, parked until its
	// context is cancelled — and it reports nothing.
	joinCtx, joinCancel := context.WithCancel(context.Background())

	joinDone := serveUserInputAsync(joinCtx, r, "s-join", params)

	joinCancel()
	<-joinDone

	if after := rec.snapshot(); len(after) != 1 {
		t.Fatalf("recorded calls after the join = %d, want unchanged 1", len(after))
	}

	// The person answers: the asker unblocks, the dispatch returns the
	// accept, and the deferred close completes the pair.
	close(release)

	primary := <-primaryDone

	if !primary.handled || primary.werr != nil {
		t.Fatalf("primary Serve handled=%v werr=%v, want a clean result", primary.handled, primary.werr)
	}

	result, ok := primary.res.(map[string]any)
	if !ok || result["action"] != "accept" {
		t.Fatalf("primary result = %v, want the accept shape", primary.res)
	}

	assertWaitPair(t, rec.snapshot(), "sess-1", "req-1")
}

// waitDeclineArm is one decline-arm table row: its asker (nil — the legacy
// no-asker decline), its params body and the identity the pair must carry.
type waitDeclineArm struct {
	name        string
	asker       acpport.UserInputAsker
	params      json.RawMessage
	wantSession string
	wantRequest string
}

// waitDeclineArms is the table over the remaining primary arms: the asker
// error, the non-accept outcome, the responder without an asker, and the
// undecodable params body.
func waitDeclineArms() []waitDeclineArm {
	errorAsker := func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
		return acpport.UserInputOutcome{}, context.DeadlineExceeded
	}

	cancelAsker := func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
		return acpport.UserInputOutcome{Action: "cancel"}, nil
	}

	return []waitDeclineArm{
		{
			name:  "the asker error declines",
			asker: errorAsker,
			params: json.RawMessage(`{"requestId":"req-err","sessionId":"` + waitDeclineSession +
				`","prompt":"Pick one","questions":[]}`),
			wantSession: waitDeclineSession,
			wantRequest: "req-err",
		},
		{
			name:  "the non-accept outcome maps through",
			asker: cancelAsker,
			params: json.RawMessage(`{"requestId":"req-dec","sessionId":"` + waitDeclineSession +
				`","prompt":"Pick one","questions":[]}`),
			wantSession: waitDeclineSession,
			wantRequest: "req-dec",
		},
		{
			name:  "no asker — the legacy decline",
			asker: nil,
			params: json.RawMessage(`{"requestId":"req-nil","sessionId":"` + waitDeclineSession +
				`","prompt":"Pick one"}`),
			wantSession: waitDeclineSession,
			wantRequest: "req-nil",
		},
		{
			// Undecodable params: no requestId survives the dig-out, so the
			// pair carries empty identities — the span itself is unchanged.
			name:        "undecodable params decline",
			asker:       cancelAsker,
			params:      json.RawMessage(`{"requestId":"req-bad","sessionId":`),
			wantSession: "",
			wantRequest: "",
		},
	}
}

// runDeclineArm serves one arm and requires the span to be exactly one true
// and one false for the row's identity.
func runDeclineArm(t *testing.T, arm waitDeclineArm) {
	t.Helper()

	rec := newWaitRecorder()

	opts := []interact.Option{interact.WithUserInputWaitObserver(rec.observe)}
	if arm.asker != nil {
		opts = append(opts, interact.WithUserInputAsker(arm.asker))
	}

	r := interact.NewResponder(opts...)

	res, werr, handled := r.Serve(context.Background(), userInputWaitEnv("s-"+arm.name, arm.params))

	if !handled {
		t.Fatal("Serve handled=false, want the decline answered")
	}

	if res == nil && werr == nil {
		t.Fatal("Serve answered neither result nor error")
	}

	assertWaitPair(t, rec.snapshot(), arm.wantSession, arm.wantRequest)
}

// TestUserInputWaitObserverSpansTheDeclineArms runs the decline-arm table:
// each arm still spans exactly one true and one false.
func TestUserInputWaitObserverSpansTheDeclineArms(t *testing.T) {
	for _, arm := range waitDeclineArms() {
		t.Run(arm.name, func(t *testing.T) {
			runDeclineArm(t, arm)
		})
	}
}
