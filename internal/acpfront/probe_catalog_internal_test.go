package acpfront

import "testing"

const (
	testReasoningMedium = "medium"
	testReasoningHigh   = "high"
	testReasoningLow    = "low"
)

func TestAdvertisedReasoningLevel(t *testing.T) {
	const (
		provider = "account:zai-individual-coding-plan"
		model    = "GLM-5.3"
	)
	ref := ModelRef{ProviderID: provider, ModelID: model}
	levels := []ReasoningLevel{{Value: testReasoningMedium}, {Value: testReasoningHigh}}
	entry := func(defLevel string, levels []ReasoningLevel) []ModelEntry {
		return []ModelEntry{{Ref: ref, ReasoningLevels: levels, DefaultLevel: defLevel}}
	}

	tests := []struct {
		name       string
		entries    []ModelEntry
		wantLevel  string
		wantLevels bool
		wantOK     bool
	}{
		{"default wins when listed", entry(testReasoningHigh, levels), testReasoningHigh, true, true},
		{
			name:       "unlisted default falls back to the first level",
			entries:    entry(testReasoningLow, levels),
			wantLevel:  testReasoningMedium,
			wantLevels: true,
			wantOK:     true,
		},
		{"level-less model omits the level", entry("", nil), "", false, true},
		{
			name:    "model absent from the catalog",
			entries: []ModelEntry{{Ref: ModelRef{ProviderID: provider, ModelID: "other"}}},
		},
		{"empty catalog", nil, "", false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			front := New(nil, WithProbeCatalog(tc.entries))

			level, hasLevels, ok := front.AdvertisedReasoningLevel(provider, model)
			if level != tc.wantLevel || hasLevels != tc.wantLevels || ok != tc.wantOK {
				t.Fatalf("AdvertisedReasoningLevel = (%q, %v, %v), want (%q, %v, %v)",
					level, hasLevels, ok, tc.wantLevel, tc.wantLevels, tc.wantOK)
			}
		})
	}
}
