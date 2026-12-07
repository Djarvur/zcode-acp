// The resume authentication contract (261128-cwy): a chat the client restores
// reaches a FRESH wrapper process, because the client ends the agent process
// on Stop and evicts it on a restart, and that client authenticates only
// after a request fails with the auth-required error, which this wrapper
// never answers. session/resume must therefore run the same silent
// authenticate chain that session/new runs, before the backend call whose
// reply becomes the restored session's recorded snapshot. Every test here
// drives the real SDK client over the composed fake back leg and reads the
// raw back-leg transcript.
package acpfront_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coder/acp-go-sdk"

	"github.com/Djarvur/zcode-acp/internal/acpfront"
	"github.com/Djarvur/zcode-acp/internal/acpport"
	"github.com/Djarvur/zcode-acp/internal/interact"
	"github.com/Djarvur/zcode-acp/internal/zcode"
	"github.com/Djarvur/zcode-acp/internal/zcode/fake"
)

// cpAnswerEnvelope is one decoded backend-side envelope: the host's answer to
// a reverse request, or the reverse request itself — the echoed id, the
// result object (its camelCase keys stay in the map), or the error.
type cpAnswerEnvelope struct {
	ID     string         `json:"id"`
	Result map[string]any `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// cpHeadersAskMarker is the runtime-headers reverse ask's wire discriminant:
// the method key exactly as the codec serializes it.
const cpHeadersAskMarker = `"method":"` + interact.MethodRequestProviderRuntimeHeaders + `"`

// The contrast's personal-provider fixtures (synthetic markers only).
const (
	// cpPersonalProvider is the scripted personal provider's id.
	cpPersonalProvider = "OpenCodeGo"

	// cpPersonalChatModel is the chat's own model, which the scripted reply
	// never lists.
	cpPersonalChatModel = "deepseek-v4.1-flash"

	// cpPersonalSiblingModel is the synthetic sibling the scripted reply
	// lists alone.
	cpPersonalSiblingModel = "deepseek-v4.1-pro"
)

// cpModelRef renders one top-level model reference: providerId and modelId
// sit on the object itself, which is where ParseSettings digs them for
// settings.model.current and settings.model.lastUsed.
func cpModelRef(providerID, modelID string) string {
	return `{"providerId":"` + providerID + `","modelId":"` + modelID + `"}`
}

// cpResumeResult builds the backend session/resume reply result: the session
// object carrying sess_cpc1 plus the given settings.model block.
func cpResumeResult(modelBlock string) json.RawMessage {
	return json.RawMessage(`{"session":{"sessionId":"` + cpCycleSessionID +
		`"},"settings":{"model":{` + modelBlock + `}}}`)
}

// cpResumeSnapshotRule is the session/resume rule whose reply carries the
// account catalog: current and lastUsed both the account GLM-5.3-Flash
// reference, available listing GLM-5.3 then GLM-5.3-Flash. The scripted
// reply does not depend on the authentication state: the fake answers it the
// same way to an authenticated and to an unauthenticated process.
func cpResumeSnapshotRule() fake.RequestRule {
	bound := cpModelRef(cpFixAccountProvider, cpFixAccountModelB)

	return fake.RequestRule{
		Method: zcode.MethodSessionResume,
		Reply: &fake.Reply{Result: cpResumeResult(`"current":` + bound + `,"lastUsed":` + bound +
			`,"available":[` + cpAccountEntry(cpFixAccountModelA) + `,` + cpAccountEntry(cpFixAccountModelB) + `]`)},
	}
}

// cpResumeRules assembles the resume legs: the coding-plan chain's push,
// refresh, probe create, probe poke and probe close, then the given resume
// rule (a parameter so the contrast substitutes its own replies), then one
// session/subscribe rule answering the resumed session with no events. The
// chain rules stay unused on a process that never authenticates: the fake's
// rule budget is a cap, not a requirement.
func cpResumeRules(resumeRule fake.RequestRule) []fake.RequestRule {
	subscribe := fake.RequestRule{
		Method: zcode.MethodSessionSubscribe,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"sessionId":"` + cpCycleSessionID + `","eventSeq":0,"events":[]}`)},
	}

	return []fake.RequestRule{
		cpAckRule(),
		cpRefreshRule(0, 0, false),
		cpProbeCreateRule(true),
		cpProbeSetModelRule(),
		cpProbeCloseRule(),
		resumeRule,
		subscribe,
	}
}

// cpDelayedCloseRule scripts a session/close whose reply is held for delayMs,
// so the session stays marked closing for the whole window.
func cpDelayedCloseRule(delayMs int) fake.RequestRule {
	return fake.RequestRule{
		Method:  zcode.MethodSessionClose,
		DelayMs: delayMs,
		Reply:   &fake.Reply{Result: json.RawMessage(`{"closed":true}`)},
	}
}

// cpUnboundResumeRule scripts the reply of an account chat whose snapshot
// binds no model: no current and no lastUsed, available holding the single
// builtin reference zai-api/GLM-5.3-Flash alone.
func cpUnboundResumeRule() fake.RequestRule {
	builtin := cpModelRef(corpusProviderID, corpusModelID)

	return fake.RequestRule{
		Method: zcode.MethodSessionResume,
		Reply:  &fake.Reply{Result: cpResumeResult(`"available":[{"ref":` + builtin + `}]`)},
	}
}

// cpOtherPersonalResumeRule scripts the reply of a personal-provider chat
// whose snapshot does not list the chat's own model: current and lastUsed
// both the provider's synthetic sibling, available listing that sibling alone.
func cpOtherPersonalResumeRule() fake.RequestRule {
	sibling := cpModelRef(cpPersonalProvider, cpPersonalSiblingModel)

	return fake.RequestRule{
		Method: zcode.MethodSessionResume,
		Reply: &fake.Reply{Result: cpResumeResult(`"current":` + sibling + `,"lastUsed":` + sibling +
			`,"available":[{"ref":` + sibling + `}]`)},
	}
}

// cpDecodeEnvelope decodes one recorded backend-side wire line, failing the
// test when its bytes do not decode.
func cpDecodeEnvelope(t *testing.T, line string) cpAnswerEnvelope {
	t.Helper()

	var env cpAnswerEnvelope
	if err := json.Unmarshal([]byte(line), &env); err != nil {
		t.Fatalf("decode a backend-side wire line: %v (%s)", err, line)
	}

	return env
}

// mustResumeCycleSession resumes sess_cpc1 through the real SDK client on the
// scripted workspace path.
func mustResumeCycleSession(ctx context.Context, t *testing.T, h *FrontHarness) {
	t.Helper()

	if _, err := h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(cpCycleSessionID),
		Cwd:       cpCycleWorkspace,
	}); err != nil {
		t.Fatalf("session/resume: %v", err)
	}
}

// mustEndTurnPrompt sends one prompt on the resumed session and requires it
// to resolve as a completed turn.
func mustEndTurnPrompt(ctx context.Context, t *testing.T, h *FrontHarness, text string) {
	t.Helper()

	resp, err := h.client.Prompt(ctx, slashPrompt(cpCycleSessionID, text))
	if err != nil {
		t.Fatalf("prompt %q: %v", text, err)
	}

	if resp.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("prompt %q stopReason = %q, want %q", text, resp.StopReason, acp.StopReasonEndTurn)
	}
}

// mustCleanTranscript closes the back leg and returns its transcript, failing
// when the fake recorded a verdict error.
func mustCleanTranscript(t *testing.T, h *FrontHarness) fake.Transcript {
	t.Helper()

	tr, err := h.Transcript(t)
	if err != nil {
		t.Fatalf("the resumed session's backend exchange is not clean: %v", err)
	}

	return tr
}

// assertAuthChainPrecedesResume is the frame-order lock: exactly one backend
// session/resume, and exactly one push frame and one refresh frame, each
// recorded before that resume.
func assertAuthChainPrecedesResume(t *testing.T, tr fake.Transcript) {
	t.Helper()

	resumeIdx := transcriptMethodIndexes(tr, zcode.MethodSessionResume)
	if len(resumeIdx) != 1 {
		t.Fatalf("back leg recorded %d session/resume frame(s), want exactly 1", len(resumeIdx))
	}

	for _, step := range []struct {
		method string
		label  string
	}{
		{zcode.MethodProviderUpdateAccountConfig, "provider/updateAccountConfig"},
		{zcode.MethodProviderRefreshRegistry, "provider/refreshRegistry"},
	} {
		idx := transcriptMethodIndexes(tr, step.method)
		if len(idx) != 1 || idx[0] >= resumeIdx[0] {
			t.Fatalf("the silent authenticate chain did not run before the resume: "+
				"%d %s frame(s) on the back leg (want exactly 1, preceding session/resume)",
				len(idx), step.label)
		}
	}
}

// turnCredentialsAnswer returns the host's answer to the TURN's runtime-headers
// ask. The turn's ask is the one backend-to-host frame that names the resumed
// session: the probe's own ask names its probe session instead.
func turnCredentialsAnswer(t *testing.T, tr fake.Transcript) cpAnswerEnvelope {
	t.Helper()

	asks := []string{}

	for _, line := range tr.Lines {
		if line.Dir == fake.DirOut && strings.Contains(line.JSON, cpHeadersAskMarker) &&
			strings.Contains(line.JSON, cpCycleSessionID) {
			asks = append(asks, line.JSON)
		}
	}

	if len(asks) != 1 {
		t.Fatalf("transcript records %d runtime-headers ask(s) for the resumed session, "+
			"want exactly the turn's one", len(asks))
	}

	id := cpDecodeEnvelope(t, asks[0]).ID
	answerIdx := transcriptIndex(t, tr, string(fake.DirIn), `"id":"`+id+`"`,
		"answer to the turn's runtime-headers ask")

	return cpDecodeEnvelope(t, tr.Lines[answerIdx].JSON)
}

// assertTurnCredentialsAnsweredWithPAT requires the turn's runtime-headers
// answer to be the success arm: headersApplied true with the fixture PAT. A
// coded error there means the process never authenticated.
func assertTurnCredentialsAnsweredWithPAT(t *testing.T, answer cpAnswerEnvelope) {
	t.Helper()

	if answer.Error != nil {
		t.Fatalf("the turn's runtime-headers ask was answered with a coded error (%d %q) "+
			"— the process never authenticated, so no PAT could be served",
			answer.Error.Code, answer.Error.Message)
	}

	headersApplied, _ := answer.Result["headersApplied"].(bool)
	if !headersApplied {
		t.Fatalf("the turn's runtime-headers answer carried headersApplied %v, want true",
			answer.Result["headersApplied"])
	}

	requestAuth, _ := answer.Result["requestAuth"].(map[string]any)
	apiKey, _ := requestAuth["apiKey"].(string)

	if apiKey != cpFixPatToken {
		t.Fatalf("the turn's runtime-headers answer served apiKey %q, want the fixture PAT", apiKey)
	}
}

// cpSessionFrames returns every host-to-backend frame that names the method
// AND the resumed session, in wire order. The session filter matters once the
// resume authenticates: the chain's probe issues a session/setModel of its
// own, for its probe session.
func cpSessionFrames(tr fake.Transcript, method string) []string {
	frames := []string{}

	for _, line := range tr.Lines {
		if line.Dir == fake.DirIn && strings.Contains(line.JSON, `"method":"`+method+`"`) &&
			strings.Contains(line.JSON, cpCycleSessionID) {
			frames = append(frames, line.JSON)
		}
	}

	return frames
}

// assertResumedModelCommandReachedBackend requires exactly one session/setModel
// frame for the resumed session — the accepted model command — naming the
// selected model.
func assertResumedModelCommandReachedBackend(t *testing.T, tr fake.Transcript) {
	t.Helper()

	setModels := cpSessionFrames(tr, zcode.MethodSessionSetModel)
	if len(setModels) != 1 {
		t.Fatalf("back leg recorded %d session/setModel frame(s) for the resumed session, "+
			"want exactly 1 (the accepted model command)", len(setModels))
	}

	if !strings.Contains(setModels[0], `"modelId":"`+cpFixAccountModelB+`"`) {
		t.Fatalf("the model command's setModel frame = %s, want modelId %s", setModels[0], cpFixAccountModelB)
	}
}

// assertCredentialsAskServed is the composed lock on the restored chat: the
// turn's runtime-headers answer served the PAT, exactly two asks reached the
// backend (the probe's and the turn's) and none was left unanswered, the mint
// count stayed one, and the accepted model command reached the backend once.
func assertCredentialsAskServed(t *testing.T, h *FrontHarness, pat *scriptedPat) {
	t.Helper()

	// The verdict error is reported only AFTER the answer is decoded: an ask
	// answered with an error envelope surfaces as the fake's generic
	// undecodable-answer text, which would hide the planned message.
	tr, trErr := h.Transcript(t)

	assertTurnCredentialsAnsweredWithPAT(t, turnCredentialsAnswer(t, tr))

	if trErr != nil {
		t.Fatalf("fake transcript: %v", trErr)
	}

	asks, notes := 0, 0

	for _, line := range tr.Lines {
		if line.Dir == fake.DirOut && strings.Contains(line.JSON, cpHeadersAskMarker) {
			asks++
		}

		if line.Dir == fake.DirNote &&
			strings.Contains(line.JSON, interact.MethodRequestProviderRuntimeHeaders) {
			notes++
		}
	}

	if asks != 2 || notes != 0 {
		t.Fatalf("transcript records %d runtime-headers ask(s) and %d unanswered note(s), "+
			"want exactly 2 asks (the probe's and the turn's) and 0 notes", asks, notes)
	}

	if calls := pat.count(); calls != 1 {
		t.Fatalf("PAT minted %d time(s), want exactly one (the chain's eager mint; "+
			"the turn's ask served from the cache)", calls)
	}

	assertResumedModelCommandReachedBackend(t, tr)
}

// resumeWhileClosing lands one resume of the resumed session inside its own
// closing window: the delayed close reply holds the session marked closing
// for 600 ms, the resume arrives 100 ms in and takes the coded closing
// rejection, and the close itself completes cleanly.
func resumeWhileClosing(ctx context.Context, t *testing.T, h *FrontHarness) {
	t.Helper()

	closeDone := make(chan error, 1)

	go func() {
		_, err := h.client.CloseSession(ctx, acp.CloseSessionRequest{
			SessionId: acp.SessionId(cpCycleSessionID),
		})
		closeDone <- err
	}()

	time.Sleep(100 * time.Millisecond)

	_, err := h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(cpCycleSessionID),
		Cwd:       cpCycleWorkspace,
	})
	assertCodedInvalidRequest(t, err)

	if closeErr := <-closeDone; closeErr != nil {
		t.Fatalf("session/close: %v", closeErr)
	}
}

// assertResumedModelCommandRefused drives one contrast arm on its own front:
// initialize, resume under the given rule, then the chat's model command. The
// command must refuse with coded -32603 whose data.details is EXACTLY
// wantDetails, and nothing for the resumed session may reach the backend.
func assertResumedModelCommandRefused(
	t *testing.T, resumeRule fake.RequestRule, selector, wantDetails string,
) {
	t.Helper()

	h, _, _ := newCodingPlanProbeFront(t, cpResumeRules(resumeRule))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)
	mustResumeCycleSession(ctx, t, h)

	_, err := h.client.Prompt(ctx, slashPrompt(cpCycleSessionID, "/model "+selector))

	var rerr *acp.RequestError
	if !errors.As(err, &rerr) || rerr.Code != acpport.CodeInternal {
		t.Fatalf("the chat's model command must refuse with coded %d, got %v", acpport.CodeInternal, err)
	}

	tr := mustCleanTranscript(t, h)

	assertRefusalCarriage(t, teePromptError(t, h.ACPLines()), wantDetails)

	for _, method := range []string{zcode.MethodSessionSetModel, zcode.MethodSessionSend} {
		frames := cpSessionFrames(tr, method)
		if len(frames) != 0 {
			t.Fatalf("a refused model command reached the backend: %d %s frame(s) for the resumed session, want none",
				len(frames), method)
		}
	}
}

// TestResumeRunsSilentAuthBeforeBackendResume is the frame-order lock: a chat
// restored in a FRESH wrapper process gets the silent authenticate chain
// BEFORE the backend session/resume, exactly as session/new runs it before
// session/create — one provider/updateAccountConfig frame and one
// provider/refreshRegistry frame, both preceding the single resume frame —
// and the process then reads the coding-plan mode with exactly one PAT mint.
func TestResumeRunsSilentAuthBeforeBackendResume(t *testing.T) {
	h, front, pat := newCodingPlanProbeFront(t, cpResumeRules(cpResumeSnapshotRule()))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)
	mustResumeCycleSession(ctx, t, h)

	assertAuthChainPrecedesResume(t, mustCleanTranscript(t, h))

	if mode := front.AuthMode(); mode != acpfront.AuthModeCodingPlan {
		t.Fatalf("auth mode after the resume = %q, want %q", mode, acpfront.AuthModeCodingPlan)
	}

	if calls := pat.count(); calls != 1 {
		t.Fatalf("PAT minted %d time(s), want exactly one (the chain's eager mint)", calls)
	}
}

// TestResumedCodingPlanSessionServesModelCommandAndCredentials is the
// follow-up-turn lock on a restored chat: the client's model command is
// accepted (end_turn) and maps to exactly one session/setModel frame for the
// resumed session, and the next turn's runtime-headers ask is answered
// headersApplied true with the cached PAT — the second of exactly two asks,
// the probe's and the turn's — with the mint count still one.
func TestResumedCodingPlanSessionServesModelCommandAndCredentials(t *testing.T) {
	h, _, pat := newCodingPlanProbeFront(t, append(
		cpResumeRules(cpResumeSnapshotRule()), cpChatSetModelRule(), cpCycleSendRule()))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)
	mustResumeCycleSession(ctx, t, h)

	mustEndTurnPrompt(ctx, t, h, "/model "+cpCycleModelFlash)
	mustEndTurnPrompt(ctx, t, h, "continue the restored chat")

	assertCredentialsAskServed(t, h, pat)
}

// TestResumeSurvivesFailedSilentAuth is CONFIRM-GREEN by design: it guards the
// best-effort contract, which holds before and after the production call —
// before it, because no chain is ever started; after it, because a chain that
// cannot start fails and is logged. A keyring probe that fails leaves the
// resume successful, puts no authenticate traffic on the back leg, and
// records no auth mode.
func TestResumeSurvivesFailedSilentAuth(t *testing.T) {
	cfg, _, _ := codingPlanConfig(t)
	cfg.Probe = (&recordingProbe{err: context.DeadlineExceeded}).probeKeyring

	h, front, _ := newCodingPlanProbeFront(t,
		cpResumeRules(cpResumeSnapshotRule()), acpfront.WithAuth(cfg))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)
	mustResumeCycleSession(ctx, t, h)

	refreshes := transcriptMethodIndexes(mustCleanTranscript(t, h), zcode.MethodProviderRefreshRegistry)
	if len(refreshes) != 0 {
		t.Fatalf("back leg recorded %d provider/refreshRegistry frame(s), want none (the chain never started)",
			len(refreshes))
	}

	if mode := front.AuthMode(); mode != acpfront.AuthModeNone {
		t.Fatalf("auth mode after a chain that could not start = %q, want %q", mode, acpfront.AuthModeNone)
	}
}

// TestResumeRefusalsStartNoSilentAuth is CONFIRM-GREEN by design: it is a
// parity invariant whose power arrives with the production call. The probe is
// scripted to fail, so the chain leaves no traffic and records no mode and
// would start again on every later lifecycle call — its call count is the
// witness that a chain started. The empty-id, relative-cwd and closing
// refusals of session/resume must all answer before any chain starts; only
// the valid resume reaches the backend.
func TestResumeRefusalsStartNoSilentAuth(t *testing.T) {
	cfg, probe, _ := codingPlanConfig(t)
	probe.err = context.DeadlineExceeded
	cfg.Install = codingPlanFixtureInstall(t)
	cfg.ReadbackDeadline = authReadbackDeadline

	// The delayed close rule stands first: the resumed session's own close
	// consumes it, which holds the session marked closing for 600 ms.
	rules := append([]fake.RequestRule{cpDelayedCloseRule(600)},
		cpResumeRules(cpResumeSnapshotRule())...)

	h, _, _ := newCodingPlanProbeFront(t, rules, acpfront.WithAuth(cfg))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)

	_, err := h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(""),
		Cwd:       cpCycleWorkspace,
	})
	assertCodedInvalidParams(t, err)

	_, err = h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(cpCycleSessionID),
		Cwd:       "relative/restored-cwd",
	})
	assertCodedInvalidParams(t, err)

	if calls := probe.count(); calls != 0 {
		t.Fatalf("an empty-id or relative-cwd refusal started the silent authenticate chain: "+
			"%d keyring probe call(s), want 0", calls)
	}

	mustResumeCycleSession(ctx, t, h)

	before := probe.count()

	resumeWhileClosing(ctx, t, h)

	if calls := probe.count(); calls != before {
		t.Fatalf("a resume refused while closing started the silent authenticate chain: "+
			"%d keyring probe call(s) after the refusals, want %d", calls, before)
	}

	resumes := transcriptMethodIndexes(mustCleanTranscript(t, h), zcode.MethodSessionResume)
	if len(resumes) != 1 {
		t.Fatalf("back leg recorded %d session/resume frame(s), want exactly 1 (the valid resume alone)",
			len(resumes))
	}
}

// TestResumedUnauthenticatedSnapshotRefusesModelCommand is CONFIRM-GREEN by
// design (the contrast): it reproduces the logged refusal shape on the fake
// wire and stays green before and after the production call, because the
// wrapper validates the chat's model command against the recorded snapshot
// alone. Each scripted reply is the PREMISE of one logged refusal, never a
// captured reply: the production call changes what a real authenticated
// app-server answers, not this validation.
func TestResumedUnauthenticatedSnapshotRefusesModelCommand(t *testing.T) {
	t.Run("an account chat whose reply binds no model", func(t *testing.T) {
		assertResumedModelCommandRefused(t, cpUnboundResumeRule(), cpCycleModelFlash, wantNoModelSelected)
	})

	t.Run("a personal-provider chat whose reply does not list the chat's model", func(t *testing.T) {
		selector := cpPersonalProvider + "/" + cpPersonalChatModel

		assertResumedModelCommandRefused(t, cpOtherPersonalResumeRule(), selector, wantUnknownACPModel+selector)
	})
}

// TestResumedCodingPlanSessionEmitsOneCatalogFrame composes this item's
// silent chain with the catalog frame 261128-cwx emits after a successful
// resume: on an authenticated front the resumed session still receives
// exactly ONE available_commands_update — the chain's registry patch neither
// duplicates nor swallows it. newCodingPlanProbeFront already routes the
// front through the adapter, so the test needs no constructor of its own.
func TestResumedCodingPlanSessionEmitsOneCatalogFrame(t *testing.T) {
	h, _, _ := newCodingPlanProbeFront(t, cpResumeRules(cpResumeSnapshotRule()))

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	mustInitialize(ctx, t, h)
	mustResumeCycleSession(ctx, t, h)

	frames := catalogUpdateLines(h.ACPLines(), cpCycleSessionID)
	if len(frames) != 1 {
		t.Fatalf("the client collected %d available_commands_update frame(s) for the resumed session, "+
			"want exactly ONE", len(frames))
	}
}
