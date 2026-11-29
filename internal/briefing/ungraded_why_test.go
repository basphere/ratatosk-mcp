package briefing

// summary.distinct_advisories.ungraded_why (1.3.0): the ungraded advisories
// split by why the grade is missing — a dependency's, left out on purpose, or
// not found — and no split where /v2 sent no advisory_owner.
// (2026-11-29, docs/eval/mcp-hint-severity-2026-11-29 in the ratatosk app
// repository: with "ungraded 15" alone, 0 of 6 agent answers told the 13 and
// the 2 apart in their opening summary; with the split, 4 of 6.)

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/basphere/ratatosk-mcp/internal/advisory"
	"github.com/basphere/ratatosk-mcp/internal/release"
)

// withOwners gives the changes of d the advisory_owner named by id (the part of the
// change id after "#"), as /v2 sends it: a raw JSON value.
func withOwners(d *release.Doc, owners map[string]string) *release.Doc {
	for i := range d.Changes {
		_, id, _ := strings.Cut(d.Changes[i].ID, "#")
		if raw, ok := owners[id]; ok {
			d.Changes[i].AdvisoryOwner = json.RawMessage(raw)
		}
	}
	return d
}

func TestUngradedAdvisoriesSplitByWhy(t *testing.T) {
	cases := []struct {
		name string
		docs []*release.Doc
		want advisory.Counts
		json string // distinct_advisories from "ungraded" on
	}{
		// The containerd shape: the project's own graded, a dependency's left
		// out on purpose, and two nothing was found for (owner not known, and
		// the project's own without a grade).
		{"dependency and not found", []*release.Doc{withOwners(relDoc(t, "v1.2.0",
			secSpec{"own", "medium", []string{"GHSA-2222-3333-4444"}},
			secSpec{"go1", "", []string{"CVE-2026-1001"}},
			secSpec{"go2", "", []string{"CVE-2026-1002", "GHSA-3333-4444-5555"}},
			secSpec{"unknown", "", []string{"CVE-2026-1003"}},
			secSpec{"ownnull", "", []string{"CVE-2026-1004"}},
		), map[string]string{"own": `"this_project"`, "go1": `"dependency"`, "go2": `"dependency"`, "unknown": `null`, "ownnull": `"this_project"`})},
			advisory.Counts{Total: 5, Medium: 1, Ungraded: 4, UngradedWhy: advisory.UngradedWhy{DependencyOwned: 2, NoGradeFound: 2}},
			`"ungraded":4,"ungraded_why":{"dependency_owned":2,"no_grade_found":2}}`},
		// "mixed" does not say the grade is left out on purpose.
		{"mixed", []*release.Doc{withOwners(relDoc(t, "v1.2.0",
			secSpec{"m", "", []string{"CVE-2026-1001"}},
		), map[string]string{"m": `"mixed"`})},
			advisory.Counts{Total: 1, Ungraded: 1, UngradedWhy: advisory.UngradedWhy{NoGradeFound: 1}},
			`"ungraded":1,"ungraded_why":{"dependency_owned":0,"no_grade_found":1}}`},
		// One advisory, cited as a dependency's on one release and with the
		// owner not known on another: not every citing change says dependency.
		{"dependency on one release only", []*release.Doc{
			withOwners(relDoc(t, "v1.2.0", secSpec{"a", "", []string{"CVE-2026-1001"}}), map[string]string{"a": `"dependency"`}),
			withOwners(relDoc(t, "v1.3.0", secSpec{"b", "", []string{"CVE-2026-1001"}}), map[string]string{"b": `null`}),
		},
			advisory.Counts{Total: 1, Ungraded: 1, UngradedWhy: advisory.UngradedWhy{NoGradeFound: 1}},
			`"ungraded":1,"ungraded_why":{"dependency_owned":0,"no_grade_found":1}}`},
		// A dependency's advisory another change grades is graded: no split.
		{"nothing ungraded", []*release.Doc{withOwners(relDoc(t, "v1.2.0",
			secSpec{"dep", "", []string{"CVE-2026-1001"}},
			secSpec{"own", "high", []string{"CVE-2026-1001"}},
		), map[string]string{"dep": `"dependency"`, "own": `"this_project"`})},
			advisory.Counts{Total: 1, High: 1},
			`"ungraded":0}`},
		// A /v2 from before advisory_owner: the split is not made up.
		{"no owner sent", []*release.Doc{relDoc(t, "v1.2.0",
			secSpec{"a", "", []string{"CVE-2026-1001"}},
			secSpec{"b", "low", []string{"CVE-2026-1002"}},
		)},
			advisory.Counts{Total: 2, Low: 1, Ungraded: 1},
			`"ungraded":1}`},
	}
	for _, c := range cases {
		b, _ := Build(c.docs, nil, nil)
		got := b.Summary.DistinctAdvisories
		if got != c.want {
			t.Errorf("%s: distinct %+v, want %+v", c.name, got, c.want)
		}
		if got.UngradedWhy.DependencyOwned+got.UngradedWhy.NoGradeFound != got.Ungraded && got.UngradedWhy != (advisory.UngradedWhy{}) {
			t.Errorf("%s: the split does not add up to ungraded: %+v", c.name, got)
		}
		text, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(text), c.json) {
			t.Errorf("%s: answered %s, want it to end %s", c.name, text, c.json)
		}
	}
}
