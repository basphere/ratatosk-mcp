package mcpserver

// The tool descriptions and the briefing hint, as a client receives them: what
// they must say, each because an agent read the answer wrong without it.

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/basphere/ratatosk-mcp/internal/briefing"
	"github.com/basphere/ratatosk-mcp/internal/tools"
)

// "What happened to the running version after it shipped" was read as "what is
// wrong with it": an advisory_after_release is an advisory published later for
// a vulnerability that version already fixes. And list_releases, which lists by
// release date, read as the place to ask what is new about a version.
// (Independent review before the 1.0 launch, 2026-11-15.)
//
// check_stack's description leaves what an advisory_after_release is to the
// answer's hint and read_first since 1.3.0 (it has to fit 4,096 characters, see
// TestCheckStackDescriptionFitsTheCut; read_first is held in the tools
// package), and says in its own words where a defect is recorded.
func TestDescriptionsSayWhatLaterEventsMean(t *testing.T) {
	d := toolDescriptions(t)
	for _, c := range []struct{ where, text string }{
		{"check_upgrade", d["check_upgrade"]},
		{"hint", briefing.Hint(nil)},
	} {
		for _, want := range []string{"already fixes", "does not mean the release is vulnerable", "recorded on that version, not here"} {
			// hint keeps the first two; where a defect is recorded is in the
			// descriptions (hint bounded at 2,000 characters, 2026-11-20).
			if c.where == "hint" && want == "recorded on that version, not here" {
				continue
			}
			if !strings.Contains(c.text, want) {
				t.Errorf("%s does not say %q", c.where, want)
			}
		}
		if strings.Contains(c.text, "what happened to the") {
			t.Errorf("%s still says the later events are what happened to the version", c.where)
		}
	}
	for _, want := range []string{"earlier defects stay on origin version", "an empty list does not mean no defect"} {
		if !strings.Contains(d["check_stack"], want) {
			t.Errorf("check_stack does not say %q", want)
		}
	}
	if strings.Contains(d["check_stack"], "what happened to the") {
		t.Error("check_stack still says the later events are what happened to the version")
	}
	if !strings.Contains(d["get_release"], "already fixes, which does not make it vulnerable") {
		t.Errorf("get_release description: %s", d["get_release"])
	}
	lr := d["list_releases"]
	if strings.Contains(lr, "THE tool for") || !strings.Contains(lr, "/v2/events") || !strings.Contains(lr, "later_for_running") {
		t.Errorf("list_releases must say it lists by release date and where later events are: %s", lr)
	}
}

// severity:null was described as "the advisory states none". It means no grade
// was found in what was read, an advisory not yet published included: the docs
// example measured on 2026-11-03 showed GHSA-3wh4-j44w-pg92 on etcd v3.5.32 as
// null, and the same change reads medium on 2026-11-15.
// (Independent review before the 1.0 launch, 2026-11-15.)
func TestDescriptionsSayWhatSeverityNullMeans(t *testing.T) {
	d := toolDescriptions(t)
	for _, c := range []struct{ where, text string }{{"get_release", d["get_release"]}, {"hint", briefing.Hint(nil)}} {
		if strings.Contains(c.text, "states none") || !strings.Contains(c.text, "no grade was found in what was read") {
			t.Errorf("%s must say null is a grade not found: %s", c.where, c.text)
		}
	}
}

// advisory_owner (1.3.0) is described where it reaches an agent: get_release
// passes /v2's field on, and check_stack's briefing carries it (check_upgrade
// points there). Its dependency value says why severity is null — "no grade
// was found" alone reads as not checked (independent review of the plan,
// 2026-11-28); "usually", as the worker can grade a dependency's change from an
// advisory in this project's own repository.
func TestDescriptionsSayWhatAdvisoryOwnerIs(t *testing.T) {
	d := toolDescriptions(t)
	for _, name := range []string{"get_release", "check_stack"} {
		for _, want := range []string{"advisory_owner", "this_project", "dependency (severity is usually null on purpose", "mixed", "null when unknown"} {
			if !strings.Contains(d[name], want) {
				t.Errorf("%s description does not say %q", name, want)
			}
		}
	}
	if !strings.Contains(d["check_upgrade"], "the fields are described there") {
		t.Error("check_upgrade no longer points to check_stack for the fields of a briefing")
	}
}

// The text an agent reads says what a release line is, and where to read
// evidence, which a briefing does not carry.
// (1.2.0; measured answers of 2026-11-19 and 11-20 — docs/design/mcp-answer-shape.md
// in the ratatosk app repository.)
func TestDescriptionsSayWhatALineIsAndWhereEvidenceIs(t *testing.T) {
	d := toolDescriptions(t)
	for _, name := range []string{"check_stack", "check_upgrade"} {
		for _, want := range []string{"not a minor version", "same_minor", "changes_more", "get_release(project, version, changes:[id, …])"} {
			if !strings.Contains(d[name], want) {
				t.Errorf("%s description does not say %q", name, want)
			}
		}
		if strings.Contains(d[name], "the latest on the same release line") {
			t.Errorf("%s still says \"the latest on the same release line\" without saying what a line is", name)
		}
	}
	// hint keeps what reading the answer needs, within 2,000 characters; the
	// meanings it dropped are in the description (4,429 characters rode on
	// every briefing, 2026-11-20).
	if n := utf8.RuneCountInString(briefing.Hint(nil)); n > 2000 {
		t.Errorf("hint is %d characters, at most 2,000", n)
	}
	for _, want := range []string{"ONLY IF", "What is not listed is not absent", "changes_more", `kinds:["important_fixes"]`,
		"get_release(project, version, changes:[id, …])", "no evidence", "does not mean the release is vulnerable", "later_in_range",
		// What check_stack's description said until 1.3.0 and now leaves to the
		// hint (TestCheckStackDescriptionFitsTheCut).
		"security changes citing no advisory id are not in it", "add up every release in range"} {
		if !strings.Contains(briefing.Hint(nil), want) {
			t.Errorf("hint does not say %q", want)
		}
	}
	// What a field means stays in check_stack's description: the hint says
	// "Field meanings are in the tool description". Since 1.3.0 it says them in
	// fewer words (TestCheckStackDescriptionFitsTheCut); what changes_more's
	// lines and server_version carry is in docs/tools.*, and the rest of what
	// it said is in the hint, held above.
	for _, want := range []string{"excluded_on_branch", "version_read_as", "rest in also_in",
		"security_unclear: two checks disagree on whether this change is a security fix",
		"no_downgrade: upgrade cannot be rolled back", "removed_in: version when removal occurs",
		"also_required (security): actions required by release notes",
		"changes_more: overflow security, breaking, and deprecation changes, one per line", "Answers have no size cap",
		"severity: grade in this project's own advisory", "later_in_range: problems only"} {
		if !strings.Contains(d["check_stack"], want) {
			t.Errorf("check_stack description does not say %q", want)
		}
	}
	if strings.Contains(briefing.Hint(nil), "never read an omitted count as nothing to do") {
		t.Error("the hint still sends the agent to read whole releases for what changes_more lists")
	}
	for _, want := range []string{"kinds", "changes:[id, …]", "not_found"} {
		if !strings.Contains(d["get_release"], want) {
			t.Errorf("get_release description does not say %q", want)
		}
	}
	for _, want := range []string{"project keeps one project's releases", "matches"} {
		if !strings.Contains(d["search"], want) {
			t.Errorf("search description does not say %q", want)
		}
	}
}

// check_stack's and check_upgrade's first answer without detail is a route
// (1.3.0): the descriptions and the detail argument say so first, and no
// sentence still calls detail:"brief" the default.
func TestDescriptionsSayTheFirstAnswerIsARoute(t *testing.T) {
	d := toolDescriptions(t)
	for _, tool := range currentToolsList(t) {
		name := tool["name"].(string)
		if name != "check_stack" && name != "check_upgrade" {
			continue
		}
		// check_stack's description says what a route's next and verify do in
		// read_first's words since 1.3.0 (route_test.go holds read_first).
		routeWords := []string{"folded into one", "as a briefing (detail:\"brief\"", "changes_more",
			"verify call reads the evidence of its must_read lines", "get_release(project, changes:[id, …]) that of a line"}
		if name == "check_stack" {
			routeWords = []string{"Routes fold adjacent steps without must_read (never across major)", "changes_more",
				"read_first: routes (must_read, lines, next, verify)"}
		}
		if !strings.HasPrefix(d[name], `Without detail, the first answer is a route (answer_kind "route")`) {
			t.Errorf("%s description: %.200s", name, d[name])
		}
		if strings.Contains(d[name], `"brief\", default`) || strings.Contains(d[name], `brief", default`) {
			t.Errorf("%s still says brief is the default", name)
		}
		// What the route is, as it is: steps fold, next answers a briefing with
		// capped bodies, verify reads the must_read lines only (review,
		// 2026-11-23).
		for _, want := range routeWords {
			if !strings.Contains(d[name], want) {
				t.Errorf("%s description does not say %q", name, want)
			}
		}
		if strings.Contains(d[name], "in full with its next call") {
			t.Errorf("%s still says next answers a step in full", name)
		}
		// Past the cap, important fixes have no line unless kinds names them
		// (review, 2026-11-23). check_stack leaves it to read_first and the hint.
		if name == "check_upgrade" && !strings.Contains(d[name], "important fixes are only counted unless kinds names them") ||
			strings.Contains(d[name], "every other one a line in changes_more") {
			t.Errorf("%s does not say what next leaves of important fixes", name)
		}
		props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
		detail, _ := props["detail"].(map[string]any)["description"].(string)
		if !strings.HasPrefix(detail, "omit for a route") || strings.Contains(detail, "(default)") {
			t.Errorf("%s detail: %q", name, detail)
		}
	}
	if !strings.Contains(d["check_stack"], "if no component has 2+ steps, the answer is a briefing (answer_kind top-level only)") {
		t.Error("check_stack does not say what an answer of one-step components is")
	}
}

// Claude Code cuts a tool description at 4,096 characters when it loads the
// tools at startup. check_stack's (7,667 characters; 6,052 in 1.2.0) had its
// input rules, could_not_check, tracked:false and the data sentence after the
// cut (plan.md 3.3 in the ratatosk app repository,
// docs/eval/mcp-field-review-2026-11-29/, from the Claude Code documentation,
// 2026-11-28). It is held under 4,096 in characters and in bytes — which of
// the two the cut counts is not known — with what a call needs before 3,500.
func TestCheckStackDescriptionFitsTheCut(t *testing.T) {
	d := toolDescriptions(t)["check_stack"]
	if n := utf8.RuneCountInString(d); n > 4096 || len(d) > 4096 {
		t.Errorf("check_stack description is %d characters, %d bytes: at most 4,096", n, len(d))
	}
	for _, want := range []string{"running versions are never sent upstream",
		"on the hosted endpoint they transit server memory only and are not logged", "not a minor version",
		"pass tags with their prefix as published", "version_read_as", "version_source", "could_not_check",
		"tracked:false", "NOT covered", tools.DataNote} {
		i := strings.Index(d, want)
		if i < 0 {
			t.Errorf("check_stack description does not say %q", want)
			continue
		}
		if n := utf8.RuneCountInString(d[:i+len(want)]); n > 3500 {
			t.Errorf("%q ends at character %d of check_stack's description, past 3,500", want, n)
		}
	}
}
