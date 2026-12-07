package acpport

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/coder/acp-go-sdk"
)

// The shared catalog literals (goconst): the ask shapes the build/map
// locks replay.
const (
	elicitSession        = "sess-1"
	elicitPickOne        = "Pick one"
	elicitPhaseOne       = "verify phase one"
	elicitPhaseQ         = "Which phase?"
	elicitVerify         = "Verify 1"
	elicitExit           = "Exit manager"
	elicitExtrasQ        = "Which extras?"
	elicitPlanApproval   = "plan_approval"
	elicitApproveLabel   = "Approve"
	elicitApproveValue   = "approve"
	elicitPlanQ          = "Exit plan mode?"
	elicitPlanPrompt     = "Approve this plan?"
	elicitPlanDesc       = "Exit plan mode and start implementation."
	elicitAccept         = "accept"
	elicitOtherConst     = "other"
	elicitOtherTitle     = "Other"
	elicitOtherSuffix    = "_other"
	elicitTypedAnswer    = "Use Redis instead"
	elicitExtraLint      = "lint"
	elicitExtraDocs      = "docs"
	elicitTypedExtra     = "tests too"
	elicitMcpElicitation = "mcp_elicitation"
	elicitMcpQ           = "Favourite colour?"
	elicitMcpBlue        = "blue"
	elicitMcpGreen       = "green"
	elicitMcpTyped       = "red"
)

// elicitOrdinaryParams is the ordinary AskUserQuestion wire body: no
// schema discriminator, and the two label-identified options the ordinary
// arm replays (const = title = label, the answer identity is the label).
const elicitOrdinaryParams = `{
		"requestId": "req-1", "sessionId": "` + elicitSession + `", "toolName": "AskUserQuestion",
		"prompt": "` + elicitPickOne + `",
		"questions": [{"question": "` + elicitPhaseQ + `", "header": "Phase",
			"options": [
				{"value": "` + elicitVerify + `", "label": "` + elicitVerify + `",
					"description": "` + elicitPhaseOne + `"},
				{"value": "` + elicitExit + `", "label": "` + elicitExit + `"}
			],
			"multiSelect": false}]
	}`

// elicitPlanParams is the ExitPlanMode plan-approval wire body: the schema
// discriminator plus the value/title split option.
const elicitPlanParams = `{
		"requestId": "req-plan", "sessionId": "` + elicitSession + `", "toolName": "ExitPlanMode",
		"prompt": "` + elicitPlanPrompt + `",
		"schema": {"interaction": "` + elicitPlanApproval + `", "toolName": "ExitPlanMode"},
		"questions": [{"question": "` + elicitPlanQ + `", "header": "",
			"options": [{"value": "` + elicitApproveValue + `", "label": "` + elicitApproveLabel + `",
				"description": "` + elicitPlanDesc + `"}],
			"multiSelect": false}]
	}`

// elicitMcpParams is the MCP elicitation wire body: the schema
// discriminator plus one enum question whose options carry value = label on
// purpose — the shape an MCP enum declared without enumNames arrives in (the
// label defaults to the value). The bridge keeps label identity for every
// interaction except plan approval, so the consts stay blue and green.
const elicitMcpParams = `{
		"requestId": "req-mcp", "sessionId": "` + elicitSession + `", "toolName": "McpElicitation",
		"schema": {"interaction": "` + elicitMcpElicitation + `", "toolName": "McpElicitation"},
		"questions": [{"question": "` + elicitMcpQ + `", "header": "",
			"options": [{"value": "` + elicitMcpBlue + `", "label": "` + elicitMcpBlue + `"},
				{"value": "` + elicitMcpGreen + `", "label": "` + elicitMcpGreen + `"}],
			"multiSelect": false}]
	}`

// planApprovalAsk is the neutral plan-approval ask the build/map locks
// share: the schema discriminator plus the one value/title split option.
func planApprovalAsk() UserInputAsk {
	return UserInputAsk{
		RequestID:   "req-plan",
		SessionID:   elicitSession,
		ToolName:    "ExitPlanMode",
		Prompt:      elicitPlanPrompt,
		Interaction: elicitPlanApproval,
		Questions: []UserInputQuestion{{
			Question: elicitPlanQ,
			Options:  []UserInputOption{planApprovalOption()},
		}},
	}
}

// planApprovalOption is the ExitPlanMode option literal: the wire value is
// the answer identity and the label is the display title.
func planApprovalOption() UserInputOption {
	return UserInputOption{Value: elicitApproveValue, Label: elicitApproveLabel, Description: elicitPlanDesc}
}

// ordinaryAsk decodes the ordinary AskUserQuestion params body, failing the
// test on a broken fixture.
func ordinaryAsk(t *testing.T) UserInputAsk {
	t.Helper()

	ask, err := DecodeUserInputAsk(json.RawMessage(elicitOrdinaryParams))
	if err != nil {
		t.Fatalf("decode ordinary: %v", err)
	}

	return ask
}

// mcpAsk decodes the MCP elicitation params body, failing the test on a
// broken fixture — the schema discriminator must ride the decoded ask.
func mcpAsk(t *testing.T) UserInputAsk {
	t.Helper()

	ask, err := DecodeUserInputAsk(json.RawMessage(elicitMcpParams))
	if err != nil {
		t.Fatalf("decode MCP elicitation: %v", err)
	}

	if ask.Interaction != elicitMcpElicitation {
		t.Fatalf("MCP elicitation interaction = %q, want %q", ask.Interaction, elicitMcpElicitation)
	}

	return ask
}

// requireOnlyQ1 locks the built form's properties object down to the single
// q1 question property — no Other companion rides along — and returns the
// q1.oneOf choice list as decoded option objects.
func requireOnlyQ1(t *testing.T, req acp.CreateElicitationRequest) []map[string]any {
	t.Helper()

	if props := formPropertiesJSON(t, req); len(props) != 1 {
		t.Fatalf("schema properties = %d (%v), want only the q1 question property",
			len(props), slices.Sorted(maps.Keys(props)))
	}

	return formOneOfJSON(t, req)
}

// multiPick is the client's accept content holding only the q1 string-array
// pick.
func multiPick(picked ...string) map[string]acp.ElicitationContentValue {
	return map[string]acp.ElicitationContentValue{
		"q1": acp.NewElicitationContentValueStringArray(picked...),
	}
}

// assertNoAnswers locks an accept outcome that carries no answer entry at
// all.
func assertNoAnswers(t *testing.T, out UserInputOutcome) {
	t.Helper()

	if out.Action != elicitAccept || len(out.Answers) != 0 {
		t.Fatalf("outcome = %+v, want accept with no answer entry", out)
	}
}

// assertOtherChoice locks one enum option as the automatic Other choice.
func assertOtherChoice(t *testing.T, opt acp.EnumOption) {
	t.Helper()

	if opt.Const != elicitOtherConst || opt.Title != elicitOtherTitle {
		t.Fatalf("option = %+v, want the Other choice (const %q, title %q)", opt, elicitOtherConst, elicitOtherTitle)
	}
}

// formSchemaJSON returns the built form's requestedSchema as decoded JSON:
// the wire-shape locks ride the bytes the client parses — the SDK union
// marshals its own variant tag — not the Go structs.
func formSchemaJSON(t *testing.T, req acp.CreateElicitationRequest) map[string]any {
	t.Helper()

	if req.Form == nil {
		t.Fatal("the elicitation carries no form")
	}

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal the elicitation: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode the elicitation JSON: %v", err)
	}

	schema, ok := decoded["requestedSchema"].(map[string]any)
	if !ok {
		t.Fatalf("the elicitation JSON carries no form schema: %s", raw)
	}

	return schema
}

// formPropertiesJSON returns the built form's properties object as decoded
// JSON.
func formPropertiesJSON(t *testing.T, req acp.CreateElicitationRequest) map[string]any {
	t.Helper()

	return requireJSONObject(t, formSchemaJSON(t, req), "properties")
}

// formOneOfJSON returns the built form's q1.oneOf choice list as decoded
// option objects.
func formOneOfJSON(t *testing.T, req acp.CreateElicitationRequest) []map[string]any {
	t.Helper()

	return requireJSONArray(t, requireJSONObject(t, formPropertiesJSON(t, req), "q1"), "oneOf")
}

// requireJSONObject returns the named object member of a decoded JSON
// object, failing the test when it is absent or not an object.
func requireJSONObject(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()

	child, ok := parent[key].(map[string]any)
	if !ok {
		t.Fatalf("JSON %q = %#v, want an object", key, parent[key])
	}

	return child
}

// requireJSONArray returns the named array member of a decoded JSON object,
// every element being an object.
func requireJSONArray(t *testing.T, parent map[string]any, key string) []map[string]any {
	t.Helper()

	members, ok := parent[key].([]any)
	if !ok {
		t.Fatalf("JSON %q = %#v, want an array", key, parent[key])
	}

	items := make([]map[string]any, 0, len(members))
	for i, member := range members {
		item, ok := member.(map[string]any)
		if !ok {
			t.Fatalf("JSON %q[%d] = %#v, want an object", key, i, member)
		}

		items = append(items, item)
	}

	return items
}

// requireJSONString returns the named string member of a decoded JSON
// object.
func requireJSONString(t *testing.T, parent map[string]any, key string) string {
	t.Helper()

	member, ok := parent[key].(string)
	if !ok {
		t.Fatalf("JSON %q = %#v, want a string", key, parent[key])
	}

	return member
}

// oneOfConsts lists the const values of a decoded choice list, in order.
func oneOfConsts(t *testing.T, options []map[string]any) []string {
	t.Helper()

	consts := make([]string, 0, len(options))
	for _, opt := range options {
		consts = append(consts, requireJSONString(t, opt, "const"))
	}

	return consts
}

// assertTrailingOtherChoice locks the last entry of a decoded choice list as
// the Other choice.
func assertTrailingOtherChoice(t *testing.T, options []map[string]any) {
	t.Helper()

	if len(options) == 0 {
		t.Fatal("the choice list is empty, want the trailing Other choice")
	}

	assertOtherChoice(t, acp.EnumOption{
		Const: requireJSONString(t, options[len(options)-1], "const"),
		Title: requireJSONString(t, options[len(options)-1], "title"),
	})
}

// assertOtherCompanionJSON locks a question's qN_other text companion on the
// built form's JSON: a plain string property with no enum, oneOf or format.
func assertOtherCompanionJSON(t *testing.T, req acp.CreateElicitationRequest, key string) {
	t.Helper()

	companion := requireJSONObject(t, formPropertiesJSON(t, req), key+elicitOtherSuffix)
	if got := requireJSONString(t, companion, "type"); got != "string" {
		t.Fatalf("%s%s type = %q, want a plain string property", key, elicitOtherSuffix, got)
	}

	for _, constraint := range []string{"enum", "oneOf", "format"} {
		if _, ok := companion[constraint]; ok {
			t.Fatalf("%s%s carries %q = %#v, want a free-text field",
				key, elicitOtherSuffix, constraint, companion[constraint])
		}
	}
}

// acceptWith builds the client's accept response over one content map.
func acceptWith(content map[string]acp.ElicitationContentValue) acp.CreateElicitationResponse {
	return acp.CreateElicitationResponse{Accept: &acp.CreateElicitationAccept{
		Action:  elicitAccept,
		Content: content,
	}}
}

// singlePick is the client's accept content holding only the q1 string pick.
func singlePick(picked string) map[string]acp.ElicitationContentValue {
	return map[string]acp.ElicitationContentValue{
		"q1": acp.NewElicitationContentValueString(picked),
	}
}

// withTyped adds the q1_other typed companion to an accept content map — the
// pick stays whatever the map already holds, so a nil map is typed text with
// no pick at all.
func withTyped(content map[string]acp.ElicitationContentValue,
	typed string,
) map[string]acp.ElicitationContentValue {
	if content == nil {
		content = map[string]acp.ElicitationContentValue{}
	}

	content["q1"+elicitOtherSuffix] = acp.NewElicitationContentValueString(typed)

	return content
}

// assertAnswer locks one mapped outcome: accept, with the question answered
// by want — a blank want demands no entry at all, because a blank answer is
// never sent.
func assertAnswer(t *testing.T, out UserInputOutcome, question, want string) {
	t.Helper()

	if out.Action != elicitAccept {
		t.Fatalf("action = %q, want %q", out.Action, elicitAccept)
	}

	got, ok := out.Answers[question]
	if want == "" && ok {
		t.Fatalf("answers[%s] = %q, want no entry for the question", question, got)
	}

	if want != "" && got != want {
		t.Fatalf("answers[%s] = %q, want %q", question, got, want)
	}
}

// requireStringProperty returns the named string property of the form or
// fails the test (the single-select and free-text arms both use it).
func requireStringProperty(t *testing.T, req acp.CreateElicitationRequest,
) *acp.ElicitationPropertySchemaString {
	t.Helper()

	if req.Form == nil {
		t.Fatal("the elicitation carries no form")
	}

	prop, ok := req.Form.RequestedSchema.Properties["q1"]
	if !ok || prop.String == nil {
		t.Fatalf("q1 property missing or not a string variant: %+v", prop)
	}

	return prop.String
}

// requirePlanApprovalOption pulls the single plan-approval enum option out
// of the q1 property, checking the question title on the way.
func requirePlanApprovalOption(t *testing.T, req acp.CreateElicitationRequest) acp.EnumOption {
	t.Helper()

	prop := requireStringProperty(t, req)
	if prop.Title == nil || *prop.Title != elicitPlanQ {
		t.Fatalf("q1 title = %+v, want the question text", prop.Title)
	}

	if len(prop.OneOf) != 1 {
		t.Fatalf("q1 oneOf = %+v, want the one plan-approval option", prop.OneOf)
	}

	return prop.OneOf[0]
}

// assertPlanApprovalEnumOption locks const = wire value, title = display
// label, and the helper description.
func assertPlanApprovalEnumOption(t *testing.T, opt acp.EnumOption) {
	t.Helper()

	if opt.Const != elicitApproveValue || opt.Title != elicitApproveLabel {
		t.Fatalf("option = %+v, want const=%q title=%q", opt, elicitApproveValue, elicitApproveLabel)
	}

	if opt.Description == nil || *opt.Description != elicitPlanDesc {
		t.Fatalf("option description = %+v, want %q", opt.Description, elicitPlanDesc)
	}
}

// TestBuildElicitationRequest locks the form mapping (UIB-02): one
// index-keyed property per question — single-select → string with titled
// oneOf options (const=label, title=label, description), multiSelect →
// array with titled anyOf items; the message rides the ask's prompt; the
// session scope carries the id.
func TestBuildElicitationRequest(t *testing.T) {
	ask := UserInputAsk{
		RequestID: "req-1",
		SessionID: elicitSession,
		Prompt:    elicitPickOne,
		Questions: []UserInputQuestion{
			{
				Question: elicitPhaseQ,
				Header:   "Phase",
				Options: []UserInputOption{
					{Label: elicitVerify, Description: elicitPhaseOne},
					{Label: elicitExit},
				},
			},
			{
				Question:    elicitExtrasQ,
				Header:      "Extras",
				MultiSelect: true,
				Options: []UserInputOption{
					{Label: "lint"},
					{Label: "docs"},
				},
			},
		},
	}

	req := BuildElicitationRequest(ask)

	if req.Form == nil {
		t.Fatal("the elicitation carries no form")
	}

	if req.Form.Message != "Pick one" || req.Form.Mode != "form" {
		t.Fatalf("form message/mode = %q/%q, want the prompt and the form mode", req.Form.Message, req.Form.Mode)
	}

	if req.Form.Session == nil || req.Form.Session.SessionId != elicitSession {
		t.Fatalf("form session scope = %+v, want sess-1", req.Form.Session)
	}

	props := req.Form.RequestedSchema.Properties
	if len(props) != 4 {
		t.Fatalf("schema properties = %d, want 4 (one per question plus its Other companion)", len(props))
	}

	assertSingleSelect(t, props)
	assertMultiSelect(t, props)
}

// TestBuildElicitationRequestOtherChoice locks the ordinary ask's wire shape
// on the JSON the client parses: q1.oneOf lists the agent's options and then
// the Other choice, q1_other is a plain string companion with no enum, oneOf
// or format, and nothing is required — every question stays skippable.
func TestBuildElicitationRequestOtherChoice(t *testing.T) {
	req := BuildElicitationRequest(ordinaryAsk(t))

	options := formOneOfJSON(t, req)
	if len(options) != 3 {
		t.Fatalf("q1 oneOf = %d entries (%q), want the two options plus the Other choice",
			len(options), oneOfConsts(t, options))
	}

	got, want := oneOfConsts(t, options), []string{elicitVerify, elicitExit, elicitOtherConst}
	if !slices.Equal(got, want) {
		t.Fatalf("q1 oneOf consts = %q, want %q", got, want)
	}

	assertTrailingOtherChoice(t, options)
	assertOtherCompanionJSON(t, req, "q1")

	if _, ok := formSchemaJSON(t, req)["required"]; ok {
		t.Fatal("the schema lists required properties, want none (every question stays skippable)")
	}
}

// TestBuildElicitationRequestPlanApproval locks the plan-approval arm: the
// enum const is the wire option value, the title stays the display label,
// and an empty wire value falls back to the label identity.
func TestBuildElicitationRequestPlanApproval(t *testing.T) {
	assertPlanApprovalEnumOption(t, requirePlanApprovalOption(t, BuildElicitationRequest(planApprovalAsk())))

	t.Run("empty wire value falls back to the label", func(t *testing.T) {
		ask := planApprovalAsk()
		ask.Questions[0].Options[0].Value = ""

		opt := requirePlanApprovalOption(t, BuildElicitationRequest(ask))
		if opt.Const != elicitApproveLabel || opt.Title != elicitApproveLabel {
			t.Fatalf("option = %+v, want const=title=%q", opt, elicitApproveLabel)
		}
	})
}

// TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks locks the scope of
// the Other wiring on the JSON the client parses: plan approval and MCP
// elicitation keep their exact enum — no Other choice, no text companion.
func TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks(t *testing.T) {
	t.Run("plan approval", func(t *testing.T) {
		options := requireOnlyQ1(t, BuildElicitationRequest(planApprovalAsk()))
		if got, want := oneOfConsts(t, options), []string{elicitApproveValue}; !slices.Equal(got, want) {
			t.Fatalf("q1 oneOf consts = %q, want only %q", got, want)
		}
	})

	t.Run("MCP elicitation", func(t *testing.T) {
		options := requireOnlyQ1(t, BuildElicitationRequest(mcpAsk(t)))
		if got, want := oneOfConsts(t, options), []string{elicitMcpBlue, elicitMcpGreen}; !slices.Equal(got, want) {
			t.Fatalf("q1 oneOf consts = %q, want exactly %q", got, want)
		}
	})
}

// assertSingleSelect locks the q1 property: the string variant with the
// question title and the two titled oneOf options.
func assertSingleSelect(t *testing.T, props map[string]acp.ElicitationPropertySchema) {
	t.Helper()

	single, ok := props["q1"]
	if !ok || single.String == nil {
		t.Fatalf("q1 property missing or not a string variant: %+v", single)
	}

	if single.String.Title == nil || *single.String.Title != elicitPhaseQ {
		t.Fatalf("q1 title = %+v, want the question text", single.String.Title)
	}

	if len(single.String.OneOf) != 3 {
		t.Fatalf("q1 oneOf = %+v, want the two titled options plus the Other choice", single.String.OneOf)
	}

	if single.String.OneOf[0].Const != elicitVerify || single.String.OneOf[0].Title != elicitVerify {
		t.Fatalf("q1 option[0] = %+v, want const=title=Verify 1", single.String.OneOf[0])
	}

	if single.String.OneOf[0].Description == nil || *single.String.OneOf[0].Description != "verify phase one" {
		t.Fatalf("q1 option[0] description = %+v, want the option description", single.String.OneOf[0].Description)
	}

	assertOtherChoice(t, single.String.OneOf[2])

	companion, ok := props["q1"+elicitOtherSuffix]
	if !ok || companion.String == nil {
		t.Fatalf("q1_other property missing or not a string variant: %+v", companion)
	}
}

// assertMultiSelect locks the q2 property: the titled array variant with the
// two label options plus the Other choice, and its Other companion.
func assertMultiSelect(t *testing.T, props map[string]acp.ElicitationPropertySchema) {
	t.Helper()

	multi, ok := props["q2"]
	if !ok || multi.Array == nil || multi.Array.Items.Titled == nil {
		t.Fatalf("q2 property missing or not a titled array variant: %+v", multi)
	}

	if len(multi.Array.Items.Titled.AnyOf) != 3 {
		t.Fatalf("q2 anyOf = %+v, want the two titled options plus the Other choice", multi.Array.Items.Titled.AnyOf)
	}

	assertOtherChoice(t, multi.Array.Items.Titled.AnyOf[2])

	companion, ok := props["q2"+elicitOtherSuffix]
	if !ok || companion.String == nil {
		t.Fatalf("q2_other property missing or not a string variant: %+v", companion)
	}
}

// TestBuildElicitationRequestFreeText — the no-questions arm: the form
// carries ONE text property keyed off the prompt (the free-text answer
// maps to content.answer per the broker's compat path).
func TestBuildElicitationRequestFreeText(t *testing.T) {
	req := BuildElicitationRequest(UserInputAsk{
		SessionID: elicitSession,
		Prompt:    "type something",
	})

	if req.Form == nil || len(req.Form.RequestedSchema.Properties) != 1 {
		t.Fatalf("free-text form = %+v, want one prompt property", req.Form)
	}
}

// TestMapElicitationOutcome locks the answer mapping (UIB-03): accept
// content keys (q1..qn) map back to the QUESTION TEXT with the option
// labels (multi joined ", "); decline/cancel map verbatim.
func TestMapElicitationOutcome(t *testing.T) {
	ask := UserInputAsk{
		Questions: []UserInputQuestion{
			{Question: elicitPhaseQ, Options: []UserInputOption{{Label: "Verify 1"}, {Label: "Exit manager"}}},
			{Question: elicitExtrasQ, MultiSelect: true, Options: []UserInputOption{{Label: "lint"}, {Label: "docs"}}},
		},
	}

	accept := acp.CreateElicitationResponse{Accept: &acp.CreateElicitationAccept{
		Action: elicitAccept,
		Content: map[string]acp.ElicitationContentValue{
			"q1": acp.NewElicitationContentValueString(elicitExit),
			"q2": acp.NewElicitationContentValueStringArray("lint", "docs"),
		},
	}}

	out := MapElicitationOutcome(accept, ask)
	if out.Action != elicitAccept {
		t.Fatalf("action = %q, want accept", out.Action)
	}

	if out.Answers[elicitPhaseQ] != elicitExit {
		t.Fatalf("answers[Which phase?] = %q, want the selected label", out.Answers["Which phase?"])
	}

	if out.Answers[elicitExtrasQ] != "lint, docs" {
		t.Fatalf("answers[Which extras?] = %q, want the multi-select joined", out.Answers["Which extras?"])
	}

	decline := acp.CreateElicitationResponse{Decline: &acp.CreateElicitationDecline{Action: "decline"}}
	if out := MapElicitationOutcome(decline, ask); out.Action != "decline" {
		t.Fatalf("decline mapped to %q", out.Action)
	}

	cancel := acp.CreateElicitationResponse{Cancel: &acp.CreateElicitationCancel{Action: "cancel"}}
	if out := MapElicitationOutcome(cancel, ask); out.Action != "cancel" {
		t.Fatalf("cancel mapped to %q", out.Action)
	}
}

// TestMapElicitationOutcomeOtherAnswer locks the typed-answer mapping for a
// single-select question: the Other marker resolves to the typed text, a
// listed option maps back verbatim, and the marker with blank or missing
// typed text leaves the question unanswered — the marker is never an answer.
func TestMapElicitationOutcomeOtherAnswer(t *testing.T) {
	ask := ordinaryAsk(t)

	tests := []struct {
		name    string
		content map[string]acp.ElicitationContentValue
		want    string // blank: the question carries no entry
	}{
		{
			name:    "the Other marker with typed text",
			content: withTyped(singlePick(elicitOtherConst), elicitTypedAnswer),
			want:    elicitTypedAnswer,
		},
		{name: "a listed option", content: singlePick(elicitExit), want: elicitExit},
		{name: "the Other marker with blank typed text", content: withTyped(singlePick(elicitOtherConst), "  ")},
		{name: "the Other marker alone", content: singlePick(elicitOtherConst)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertAnswer(t, MapElicitationOutcome(acceptWith(tc.content), ask), elicitPhaseQ, tc.want)
		})
	}
}

// TestMapElicitationOutcomeOtherAnswerMultiSelect locks the typed-answer
// mapping for a multi-select question: the Other marker becomes the typed
// text after the picked labels, typed text alone answers the question (with
// or without a pick to carry it), and the marker with blank or missing typed
// text contributes nothing.
func TestMapElicitationOutcomeOtherAnswerMultiSelect(t *testing.T) {
	ask := UserInputAsk{
		Questions: []UserInputQuestion{{
			Question:    elicitExtrasQ,
			MultiSelect: true,
			Options:     []UserInputOption{{Label: elicitExtraLint}, {Label: elicitExtraDocs}},
		}},
	}

	tests := []struct {
		name    string
		content map[string]acp.ElicitationContentValue
		want    string // blank: the question carries no entry
	}{
		{
			name:    "the picked labels and the Other marker",
			content: withTyped(multiPick(elicitExtraLint, elicitExtraDocs, elicitOtherConst), elicitTypedExtra),
			want:    "lint, docs, tests too",
		},
		{
			name:    "the Other marker alone",
			content: withTyped(multiPick(elicitOtherConst), elicitTypedExtra),
			want:    elicitTypedExtra,
		},
		{
			name:    "a picked label beside typed text",
			content: withTyped(multiPick(elicitExtraLint), elicitTypedExtra),
			want:    "lint, tests too",
		},
		{
			name:    "a picked label and the Other marker with no typed text",
			content: withTyped(multiPick(elicitExtraLint, elicitOtherConst), ""),
			want:    elicitExtraLint,
		},
		{
			name:    "the Other marker with blank typed text",
			content: withTyped(multiPick(elicitOtherConst), " "),
		},
		{
			name:    "typed text with no pick at all",
			content: withTyped(nil, elicitTypedExtra),
			want:    elicitTypedExtra,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertAnswer(t, MapElicitationOutcome(acceptWith(tc.content), ask), elicitExtrasQ, tc.want)
		})
	}
}

// TestMapElicitationOutcomeTypedTextWithoutMarker locks typed text that
// arrives with no Other marker for a single-select question: it answers the
// question only when nothing was picked — even with the q1 key absent — and
// a picked option outranks it.
func TestMapElicitationOutcomeTypedTextWithoutMarker(t *testing.T) {
	ask := ordinaryAsk(t)

	tests := []struct {
		name    string
		content map[string]acp.ElicitationContentValue
		want    string // blank: the question carries no entry
	}{
		{
			name:    "typed text with no pick at all",
			content: withTyped(nil, elicitTypedAnswer),
			want:    elicitTypedAnswer,
		},
		{name: "blank typed text with no pick", content: withTyped(nil, "  ")},
		{
			name:    "a picked option outranks the typed text",
			content: withTyped(singlePick(elicitExit), "leftover text"),
			want:    elicitExit,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertAnswer(t, MapElicitationOutcome(acceptWith(tc.content), ask), elicitPhaseQ, tc.want)
		})
	}
}

// TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks locks the
// other side of that scope: a non-ordinary ask never reads the typed
// companion. A question whose pick the client left out stays unanswered
// however non-blank the typed text is — plan approval must stay
// allow-only-approve and an MCP enum answer must stay inside its enum — and
// a pick beside typed text still resolves to the pick alone.
func TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks(t *testing.T) {
	t.Run("plan approval with typed text and no pick", func(t *testing.T) {
		assertNoAnswers(t, MapElicitationOutcome(acceptWith(withTyped(nil, elicitApproveValue)), planApprovalAsk()))
	})

	t.Run("MCP elicitation with typed text and no pick", func(t *testing.T) {
		assertNoAnswers(t, MapElicitationOutcome(acceptWith(withTyped(nil, elicitMcpTyped)), mcpAsk(t)))
	})

	t.Run("MCP elicitation keeps a single pick beside typed text", func(t *testing.T) {
		content := withTyped(singlePick(elicitMcpBlue), elicitMcpTyped)
		assertAnswer(t, MapElicitationOutcome(acceptWith(content), mcpAsk(t)), elicitMcpQ, elicitMcpBlue)
	})

	t.Run("MCP elicitation keeps a multi-select pick beside typed text", func(t *testing.T) {
		ask := mcpAsk(t)
		ask.Questions[0].MultiSelect = true

		content := withTyped(multiPick(elicitMcpBlue, elicitMcpGreen), elicitMcpTyped)
		assertAnswer(t, MapElicitationOutcome(acceptWith(content), ask), elicitMcpQ, "blue, green")
	})
}

// TestMapElicitationOutcomePlanApproval locks the inverse mapping: both the
// enum const and the display title normalize to the wire value; anything
// else passes through verbatim (the backend's allow-only-"approve" gate).
func TestMapElicitationOutcomePlanApproval(t *testing.T) {
	tests := []struct {
		name     string
		selected string
		want     string
	}{
		{name: "the display title", selected: elicitApproveLabel, want: elicitApproveValue},
		{name: "the wire value", selected: elicitApproveValue, want: elicitApproveValue},
		{name: "an unmatched answer", selected: "deny", want: "deny"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			content := map[string]acp.ElicitationContentValue{
				"q1": acp.NewElicitationContentValueString(tc.selected),
			}
			resp := acp.CreateElicitationResponse{Accept: &acp.CreateElicitationAccept{
				Action:  elicitAccept,
				Content: content,
			}}

			out := MapElicitationOutcome(resp, planApprovalAsk())
			if out.Action != elicitAccept {
				t.Fatalf("action = %q, want accept", out.Action)
			}

			if got := out.Answers[elicitPlanQ]; got != tc.want {
				t.Fatalf("answers[%s] = %q, want %q", elicitPlanQ, got, tc.want)
			}
		})
	}
}

// TestDecodeUserInputAsk locks the neutral ask decode (UIB-01): the full
// AskUserQuestion shape (option values/header/labels/descriptions/
// multiSelect) carries no interaction discriminator, the plan-approval body
// carries its schema discriminator and the value/title split option, the
// no-questions free-text arm stays, and the broken body fails loud.
func TestDecodeUserInputAsk(t *testing.T) {
	assertOrdinaryDecode(t)
	assertPlanApprovalDecode(t)
	assertFreeTextDecode(t)
}

// assertOrdinaryDecode locks the label-identified ordinary params body: no
// interaction discriminator and one populated wire value per option.
func assertOrdinaryDecode(t *testing.T) {
	t.Helper()

	ask, err := DecodeUserInputAsk(json.RawMessage(elicitOrdinaryParams))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if ask.Prompt != elicitPickOne || len(ask.Questions) != 1 {
		t.Fatalf("ask = %+v, want the prompt and one question", ask)
	}

	if ask.Interaction != "" {
		t.Fatalf("ordinary ask interaction = %q, want empty (no schema discriminator)", ask.Interaction)
	}

	if q := ask.Questions[0]; q.Question != elicitPhaseQ || q.Header != "Phase" ||
		len(q.Options) != 2 || q.Options[0].Value != elicitVerify || q.Options[0].Label != elicitVerify ||
		q.Options[0].Description != elicitPhaseOne || q.Options[1].Value != elicitExit {
		t.Fatalf("question = %+v, want the option values, labels, and descriptions", q)
	}
}

// assertPlanApprovalDecode locks the plan-approval params body: the schema
// discriminator and the value/title split option survive the decode.
func assertPlanApprovalDecode(t *testing.T) {
	t.Helper()

	plan, err := DecodeUserInputAsk(json.RawMessage(elicitPlanParams))
	if err != nil {
		t.Fatalf("decode plan approval: %v", err)
	}

	if plan.Interaction != elicitPlanApproval {
		t.Fatalf("plan approval interaction = %q, want %q", plan.Interaction, elicitPlanApproval)
	}

	if len(plan.Questions) != 1 || len(plan.Questions[0].Options) != 1 {
		t.Fatalf("plan approval ask = %+v, want one question with one option", plan)
	}

	if opt := plan.Questions[0].Options[0]; opt.Value != elicitApproveValue ||
		opt.Label != elicitApproveLabel || opt.Description != elicitPlanDesc {
		t.Fatalf("plan approval option = %+v, want the wire value, label, and description", opt)
	}
}

// assertFreeTextDecode locks the no-questions free-text arm and the
// broken-body loud error.
func assertFreeTextDecode(t *testing.T) {
	t.Helper()

	free, err := DecodeUserInputAsk(json.RawMessage(`{"requestId": "r", "prompt": "type"}`))
	if err != nil || len(free.Questions) != 0 || free.Prompt != "type" {
		t.Fatalf("the free-text arm = %+v (err %v), want no questions and the prompt", free, err)
	}

	if _, err := DecodeUserInputAsk(json.RawMessage(`{broken`)); err == nil {
		t.Fatal("a broken body decoded without an error — must fail loud")
	}
}

// TestUserInputAskerPlanApprovalRoundTrip locks the composed decode → build
// → client-accept → map path: a client answering with either the display
// title or the enum const lands the wire value under the question text,
// while the ordinary arm keeps the label identity end to end.
func TestUserInputAskerPlanApprovalRoundTrip(t *testing.T) {
	t.Run("plan approval answered with the display title", func(t *testing.T) {
		assertPlanApprovalRoundTrip(t, elicitApproveLabel)
	})

	t.Run("plan approval answered with the wire value", func(t *testing.T) {
		assertPlanApprovalRoundTrip(t, elicitApproveValue)
	})

	t.Run("ordinary ask keeps the label identity", func(t *testing.T) {
		assertOrdinaryRoundTrip(t)
	})
}

// assertPlanApprovalRoundTrip drives the composed asker for one accepted
// string and locks both the built form and the normalized answer.
func assertPlanApprovalRoundTrip(t *testing.T, selected string) {
	t.Helper()

	ask, err := DecodeUserInputAsk(json.RawMessage(elicitPlanParams))
	if err != nil {
		t.Fatalf("decode plan approval: %v", err)
	}

	var sent acp.CreateElicitationRequest
	outcome, err := NewUserInputAsker(captureAcceptor(&sent, selected))(context.Background(), ask)
	if err != nil {
		t.Fatalf("ask: %v", err)
	}

	if sent.Form == nil || sent.Form.Message != elicitPlanPrompt {
		t.Fatalf("form = %+v, want the plan-approval prompt", sent.Form)
	}

	if sent.Form.Session == nil || sent.Form.Session.SessionId != elicitSession {
		t.Fatalf("form session = %+v, want %q", sent.Form.Session, elicitSession)
	}

	assertPlanApprovalEnumOption(t, requirePlanApprovalOption(t, sent))

	if outcome.Action != elicitAccept {
		t.Fatalf("action = %q, want accept", outcome.Action)
	}

	if got := outcome.Answers[elicitPlanQ]; got != elicitApproveValue {
		t.Fatalf("answers[%s] = %q, want %q", elicitPlanQ, got, elicitApproveValue)
	}
}

// assertOrdinaryRoundTrip drives the composed asker over the ordinary params
// body: the built enum carries the selected label as its const and title,
// and the answer maps back under the question text unchanged.
func assertOrdinaryRoundTrip(t *testing.T) {
	t.Helper()

	ask, err := DecodeUserInputAsk(json.RawMessage(elicitOrdinaryParams))
	if err != nil {
		t.Fatalf("decode ordinary: %v", err)
	}

	var sent acp.CreateElicitationRequest
	outcome, err := NewUserInputAsker(captureAcceptor(&sent, elicitExit))(context.Background(), ask)
	if err != nil {
		t.Fatalf("ask: %v", err)
	}

	prop := requireStringProperty(t, sent)
	if len(prop.OneOf) != 3 {
		t.Fatalf("q1 oneOf = %+v, want the two label options plus the Other choice", prop.OneOf)
	}

	if prop.OneOf[1].Const != elicitExit || prop.OneOf[1].Title != elicitExit {
		t.Fatalf("q1 option[1] = %+v, want const=title=%q", prop.OneOf[1], elicitExit)
	}

	if outcome.Action != elicitAccept {
		t.Fatalf("action = %q, want accept", outcome.Action)
	}

	if got := outcome.Answers[elicitPhaseQ]; got != elicitExit {
		t.Fatalf("answers[%s] = %q, want the selected label", elicitPhaseQ, got)
	}
}

// TestUserInputAskerTypedAnswerRoundTrip locks the composed decode → build →
// client-accept → map path for a typed answer: the form the asker emits
// carries the Other choice and its companion on the JSON the client parses,
// and the typed text comes back under the question text.
func TestUserInputAskerTypedAnswerRoundTrip(t *testing.T) {
	var sent acp.CreateElicitationRequest
	content := withTyped(singlePick(elicitOtherConst), elicitTypedAnswer)

	outcome, err := NewUserInputAsker(contentAcceptor(&sent, content))(context.Background(), ordinaryAsk(t))
	if err != nil {
		t.Fatalf("ask: %v", err)
	}

	assertTrailingOtherChoice(t, formOneOfJSON(t, sent))
	assertOtherCompanionJSON(t, sent, "q1")
	assertAnswer(t, outcome, elicitPhaseQ, elicitTypedAnswer)
}

// captureAcceptor is the fake ElicitationSender: it records the built
// request and accepts the single q1 property with the given string.
func captureAcceptor(sent *acp.CreateElicitationRequest, selected string) ElicitationSender {
	return contentAcceptor(sent, singlePick(selected))
}

// contentAcceptor is the fake ElicitationSender over one explicit accept
// content: it records the built request and answers with that content.
func contentAcceptor(sent *acp.CreateElicitationRequest,
	content map[string]acp.ElicitationContentValue,
) ElicitationSender {
	return func(_ context.Context, req acp.CreateElicitationRequest) (acp.CreateElicitationResponse, error) {
		*sent = req

		return acceptWith(content), nil
	}
}
