package box

import (
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// candyContentFaults runs validateCandyContents over a one-candy envelope: a local candy with a
// package of its own, the given description and the given plan.
func candyContentFaults(description string, plan []spec.Step) []string {
	rp := &spec.ResolvedProject{
		CandyModels: map[string]spec.CandyModel{"tool": {Name: "tool", TopPackages: []string{"ripgrep"}, Plan: plan}},
		Candies:     map[string]spec.CandyView{"tool": {Description: description}},
	}
	e := &vErr{}
	validateCandyContents(newVctx(rp), e)
	return e.msgs
}

// A check: step is optional (D-VAL-1): a candy with content and a description, and no plan or no
// check among its steps, is valid.
func TestCandyWithoutChecksIsValid(t *testing.T) {
	for _, tc := range []struct {
		name string
		plan []spec.Step
	}{
		{"no plan", nil},
		{"a plan without a check step", []spec.Step{{Run: "make the tool dir", Op: spec.Op{Mkdir: "/opt/tool"}}}},
	} {
		if got := candyContentFaults("a tool", tc.plan); len(got) != 0 {
			t.Errorf("%s: validate reports %q, want no fault (D-VAL-1)", tc.name, got)
		}
	}
}

// The description stays required, and the plan steps a candy does carry are still checked.
func TestCandyDescriptionAndStepsAreStillChecked(t *testing.T) {
	if got := strings.Join(candyContentFaults("", nil), "\n"); !strings.Contains(got, "missing required `description:`") {
		t.Errorf("a candy without a description: got %q, want the missing-description fault", got)
	}
	bad := []spec.Step{{Check: "two keywords", Run: "and a run"}}
	if got := candyContentFaults("a tool", bad); len(got) == 0 {
		t.Error("a malformed plan step: got no fault, want the step's own fault")
	}
}
