package turn_test

// The human-wait hold contract (quick task 261128-sux, Task 2): a RUNNING
// turn whose session has a pending human ask — an interaction/requestUserInput
// waiting for the person to answer a form — is neither a silent provider for
// the no-progress watchdog nor a finished turn for the quiet-window fallback.
// The hold is keyed by ask: ending one ask while another is pending keeps the
// hold, and when the LAST pending ask ends the turn gets a fresh progress
// budget (and the veto count restarts). The set is cleared when a turn ends,
// so a stale form can never hold a later turn. At the inert scaffolding every
// test here fails with the turn stalled or finished while the ask is pending.
//
// Schedules follow the watchdog suite's scaling discipline: the assertions,
// not the literal millisecond, are the contract.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Djarvur/zcode-acp/internal/turn"
)

// The human-wait schedules: the stall budget the hold must outlive, the
// timing slack, the bounded context every turn runs under, and the wide
// quiet window that keeps the quiet fallback out of a watchdog decision.
const (
	humanWaitBudget      = 120 * time.Millisecond
	humanWaitSlack       = 30 * time.Millisecond
	humanWaitWindow      = 5 * time.Second
	humanWaitWideQuietMs = 1500
)

// humanWaitRun carries one Run outcome across the goroutine boundary: the
// stop reason, the error and the instant Run returned.
type humanWaitRun struct {
	reason turn.StopReason
	err    error
	at     time.Time
}

// newHumanWaitExchange builds one human-wait exchange over the stall
// scenario with the given quiet window and the stall suite's knobs, and
// arms both stall budgets at the given budget. It starts no turn: the
// notes every test records before starting are kept for that turn.
func newHumanWaitExchange(t *testing.T, quietMs int, budget time.Duration) *turnExchange {
	t.Helper()

	ex := startTurnExchangeKnobs(t, stallScenario(t, nil), quietMs, stallFloorMultiple, stallPollMs)
	ex.machine.StallTimeout = budget
	ex.machine.StallToolTimeout = budget

	return ex
}

// startHumanWaitTurnIn runs machine.Run on a goroutine under a context
// bounded by window and returns the channel on which the run reports its
// reason, its error and the instant Run returned.
func startHumanWaitTurnIn(ex *turnExchange, prompt string, window time.Duration) <-chan humanWaitRun {
	done := make(chan humanWaitRun, 1)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), window)
		defer cancel()

		reason, err := ex.machine.Run(ctx, prompt)
		done <- humanWaitRun{reason: reason, err: err, at: time.Now()}
	}()

	return done
}

// startHumanWaitTurn runs the human-wait prompt under the standard
// humanWaitWindow bound.
func startHumanWaitTurn(ex *turnExchange) <-chan humanWaitRun {
	return startHumanWaitTurnIn(ex, "human wait prompt", humanWaitWindow)
}

// releaseAsk ends one ask's hold after the given delay: a goroutine waits,
// records the instant, notes the ask ended on the machine, and reports the
// recorded instant. Call it right after startHumanWaitTurn.
func releaseAsk(ex *turnExchange, askID string, after time.Duration) <-chan time.Time {
	released := make(chan time.Time, 1)

	go func() {
		time.Sleep(after)

		at := time.Now()
		ex.machine.NoteHumanWait(askID, false)
		released <- at
	}()

	return released
}

// TestStallWatchdogHoldsWhileHumanAskPending: a RUNNING turn with a pending
// human ask outlives a no-progress budget it would otherwise exceed — the
// watchdog fires only after the ask ended and a fresh budget has elapsed,
// with exactly one session/stop on the wire.
func TestStallWatchdogHoldsWhileHumanAskPending(t *testing.T) {
	ex := newHumanWaitExchange(t, humanWaitWideQuietMs, humanWaitBudget)
	ex.machine.NoteHumanWait("ask-1", true)

	done := startHumanWaitTurn(ex)
	released := releaseAsk(ex, "ask-1", 3*humanWaitBudget)

	run := <-done
	releaseAt := <-released

	if run.err != nil {
		t.Fatalf("Run: %v", run.err)
	}

	if run.reason != turn.StopError {
		t.Fatalf("Run reason = %q, want %q (the held turn still ends an honest stall)", run.reason, turn.StopError)
	}

	assertResolution(t, ex.spy, turn.StopError, turn.SignalStall)

	res := ex.spy.snapshot()[0]

	if res.At.Sub(releaseAt) < humanWaitBudget-humanWaitSlack {
		t.Fatalf("the turn stalled at %v, the ask released at %v — want at least one budget after the release",
			res.At, releaseAt)
	}

	tr := finishWithTranscript(t, ex)

	if stops := inLineCount(tr, `"method":"session/stop"`); stops != 1 {
		t.Fatalf("session/stop frames on the wire = %d, want exactly 1 (one watchdog stop after the release)", stops)
	}
}

// TestQuietWindowHoldsWhileHumanAskPending: a RUNNING turn with a pending
// human ask is not resolved by a quiet-window settle; when the last ask ends
// the next settle resolves it as completed — with zero session/stop frames.
func TestQuietWindowHoldsWhileHumanAskPending(t *testing.T) {
	ex := newHumanWaitExchange(t, 40, 5*time.Second)
	ex.machine.NoteHumanWait("ask-1", true)

	done := startHumanWaitTurn(ex)
	released := releaseAsk(ex, "ask-1", 300*time.Millisecond)

	run := <-done
	releaseAt := <-released

	if run.err != nil {
		t.Fatalf("Run: %v", run.err)
	}

	if run.reason != turn.StopCompleted {
		t.Fatalf("Run reason = %q, want %q (the quiet fallback owns the completion)", run.reason, turn.StopCompleted)
	}

	assertResolution(t, ex.spy, turn.StopCompleted, turn.SignalQuietWindow)

	res := ex.spy.snapshot()[0]

	if res.At.Before(releaseAt) {
		t.Fatalf("the quiet window finished the turn at %v, before the ask released at %v", res.At, releaseAt)
	}

	tr := finishWithTranscript(t, ex)

	if stops := inLineCount(tr, `"method":"session/stop"`); stops != 0 {
		t.Fatalf("session/stop frames on the wire = %d, want 0 (a quiet completion stops nothing)", stops)
	}
}

// TestHumanWaitIsKeyedByAsk: ending one ask keeps the hold while another is
// pending, and an end note for an ask that was never noted changes nothing —
// the watchdog fires only past a fresh budget after the LAST ask ends.
func TestHumanWaitIsKeyedByAsk(t *testing.T) {
	ex := newHumanWaitExchange(t, humanWaitWideQuietMs, humanWaitBudget)
	ex.machine.NoteHumanWait("ask-1", true)
	ex.machine.NoteHumanWait("ask-2", true)
	ex.machine.NoteHumanWait("ask-never-noted", false)

	done := startHumanWaitTurn(ex)
	release1 := releaseAsk(ex, "ask-1", humanWaitBudget)
	release2 := releaseAsk(ex, "ask-2", 3*humanWaitBudget)

	run := <-done
	<-release1
	release2At := <-release2

	if run.err != nil {
		t.Fatalf("Run: %v", run.err)
	}

	assertResolution(t, ex.spy, turn.StopError, turn.SignalStall)

	res := ex.spy.snapshot()[0]

	if res.At.Sub(release2At) < humanWaitBudget-humanWaitSlack {
		t.Fatalf("ending one ask released the hold while another was still pending: stalled at %v, "+
			"the later ask released at %v — want at least one budget after the later release", res.At, release2At)
	}
}

// TestHumanWaitIsClearedWhenATurnEnds: a turn that starts after a finished
// turn is not held by an ask noted earlier — the set is cleared when a turn
// ends, so the second turn's watchdog fires within its own budget.
func TestHumanWaitIsClearedWhenATurnEnds(t *testing.T) {
	ex := newHumanWaitExchange(t, humanWaitWideQuietMs, humanWaitBudget)
	ex.machine.NoteHumanWait("ask-3", true)

	// First turn — held past the base budget (the watchdog stays quiet), so
	// only its bounded context can end the run, recording no resolution.
	firstDone := startHumanWaitTurnIn(ex, "held prompt", 300*time.Millisecond)

	var first humanWaitRun

	select {
	case first = <-firstDone:
	case <-time.After(humanWaitWindow):
		t.Fatal("the held first turn did not return")
	}

	if first.err == nil || !errors.Is(first.err, context.DeadlineExceeded) {
		t.Fatalf("the held turn ended by %v, want the context deadline", first.err)
	}

	if got := ex.spy.snapshot(); len(got) != 0 {
		t.Fatalf("the held turn recorded %d resolution(s), want none", len(got))
	}

	// Second turn — the set died with the first turn, so the watchdog fires
	// within three budgets of the turn's own start.
	start := time.Now()
	secondDone := startHumanWaitTurn(ex)

	run := <-secondDone

	if run.err != nil {
		t.Fatalf("second Run: %v", run.err)
	}

	if run.reason != turn.StopError {
		t.Fatalf("second turn reason = %q, want %q", run.reason, turn.StopError)
	}

	assertResolution(t, ex.spy, turn.StopError, turn.SignalStall)

	res := ex.spy.snapshot()[0]

	if elapsed := res.At.Sub(start); elapsed > 3*humanWaitBudget+humanWaitSlack {
		t.Fatalf("a turn that starts after a finished turn began held by an earlier ask: "+
			"stalled %v after its start, want within three budgets", elapsed)
	}
}
