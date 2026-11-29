package briefing

// The hint (1.3.0): a briefing with a change to show carries the full hint,
// word for word as before; when no briefing of the answer has one, the answer
// carries the short hint, which says only what that answer has.
// (The owner, 2026-11-28 — docs/eval/mcp-field-review-2026-11-29 in the
// ratatosk app repository: 6 of 33 recorded answers had nothing to show, and
// the hint was 1,869 of their 2,329 to 2,947 characters.)

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/basphere/ratatosk-mcp/internal/advisory"
	"github.com/basphere/ratatosk-mcp/internal/release"
)

// The full hint is the one answered before the short hint was added (v1.3 at
// 38df4b9) with the sentence on severity null replaced (2026-11-29, 117
// characters more): sha256 of Hint(nil) and of Hint with important_fixes named.
func TestFullHintIsAsBefore(t *testing.T) {
	for _, c := range []struct {
		kinds map[string]bool
		sum   string
		runes int
	}{
		{nil, "c4c727f9039c7262712f48481e86df450f92a77405a3a85d28f7b1365fe2b3fa", 1986},
		{map[string]bool{"important_fixes": true}, "5556467c102c3f5246977fcec37fda25fb4fda65346011dc0dc5cb3e06d0f48c", 1995},
	} {
		h := Hint(c.kinds)
		s := sha256.Sum256([]byte(h))
		if got := hex.EncodeToString(s[:]); got != c.sum || utf8.RuneCountInString(h) != c.runes {
			t.Errorf("kinds %v: hint changed (%d characters, sha256 %s)", c.kinds, utf8.RuneCountInString(h), got)
		}
	}
	// The sentences the short hint shares are the full hint's own.
	for _, s := range []string{hintOpening, hintBeforeUpgrade, hintLater, hintData} {
		if !strings.Contains(stackHint, s) {
			t.Errorf("not a sentence of the full hint: %q", s)
		}
	}
}

// quietBriefing is a briefing with nothing to show: one release with an
// enhancement only, built and narrowed as the tools do.
func quietBriefing(t *testing.T) *Briefing {
	t.Helper()
	b, _ := Build([]*release.Doc{{Version: "v1.2.1", Counts: map[string]int{"enhancements": 1},
		Changes: []release.Change{{ID: "e", Kind: "enhancements", Title: "new flag"}}}}, nil, nil)
	b.Narrow(nil)
	return &b
}

func TestAnswerHintIsShortOnlyWhenNoBriefingHasAChangeToShow(t *testing.T) {
	short := hintOpening + " " + hintNothingListed + " " + hintData
	if got := AnswerHint(nil, []*Briefing{quietBriefing(t)}, Outside{}); got != short {
		t.Errorf("a briefing with nothing to show: %q", got)
	}
	if got := AnswerHint(nil, nil, Outside{}); got != short {
		t.Errorf("an answer with no briefing (no component could be checked): %q", got)
	}
	if got := AnswerHint(nil, []*Briefing{quietBriefing(t), quietBriefing(t)}, Outside{}); got != short {
		t.Errorf("two briefings with nothing to show: %q", got)
	}

	// Each thing to show gives the full hint, for the kinds of the call.
	loud := map[string]func(b *Briefing){
		"changes":            func(b *Briefing) { b.Changes = []Change{{ID: "s", Kind: "security"}} },
		"changes_more":       func(b *Briefing) { b.ChangesMore = []MoreLine{{ID: "s", Kind: "security"}} },
		"changes_omitted":    func(b *Briefing) { b.ChangesOmitted = map[string]int{"important_fixes": 3} },
		"excluded_on_branch": func(b *Briefing) { b.ExcludedOnBranch = &ExcludedOnBranch{Security: 1} },
		// kinds narrows the lists and not the summary.
		"warnings.critical":     func(b *Briefing) { b.Summary.Warnings["critical"] = 1 },
		"warnings.no_downgrade": func(b *Briefing) { b.Summary.Warnings["no_downgrade"] = 1 },
		"distinct_advisories":   func(b *Briefing) { b.Summary.DistinctAdvisories = advisory.Counts{Total: 1, Medium: 1} },
	}
	for name, set := range loud {
		for _, kinds := range []map[string]bool{nil, {"important_fixes": true}} {
			b := quietBriefing(t)
			set(b)
			if got := AnswerHint(kinds, []*Briefing{quietBriefing(t), b}, Outside{}); got != Hint(kinds) {
				t.Errorf("%s, kinds %v: not the full hint: %.120s", name, kinds, got)
			}
		}
	}
	// A real one: a security change in range.
	sev := "high"
	b, _ := Build([]*release.Doc{{Version: "v1.2.1", Changes: []release.Change{{ID: "s", Kind: "security", Severity: &sev, Advisories: []string{"CVE-2026-0001"}}}}}, nil, nil)
	b.Narrow(map[string]bool{"breaking": true}) // kinds that leave the lists empty, the summary not
	if got := AnswerHint(map[string]bool{"breaking": true}, []*Briefing{&b}, Outside{}); got != Hint(nil) {
		t.Errorf("kinds breaking over a range with a high advisory: %.120s", got)
	}
}

// The short hint says of later events, gaps, before_upgrade and
// could_not_check only what the answer carries, and never reads a field a
// briefing with nothing to show does not have.
func TestShortHintSaysOnlyWhatTheAnswerCarries(t *testing.T) {
	withItem := quietBriefing(t)
	*withItem.Upgrade = []UpgradeItem{{Version: "v1.2.1", Section: "upgrade_guide", ID: "g", Title: "read the guide"}}
	withLater := quietBriefing(t)
	*withLater.LaterInRange = []json.RawMessage{json.RawMessage(`{"type":"known_issue_fixed"}`)}
	for _, c := range []struct {
		name string
		bs   []*Briefing
		o    Outside
		want []string
	}{
		{"nothing else", []*Briefing{quietBriefing(t)}, Outside{}, nil},
		{"could_not_check", []*Briefing{quietBriefing(t)}, Outside{CouldNotCheck: true}, []string{hintCouldNotCheck}},
		{"gaps", []*Briefing{quietBriefing(t)}, Outside{Gaps: true}, []string{hintGaps}},
		{"before_upgrade", []*Briefing{quietBriefing(t), withItem}, Outside{}, []string{hintBeforeUpgrade}},
		{"later_for_running or later_for_from", []*Briefing{quietBriefing(t)}, Outside{Later: true}, []string{hintLater}},
		{"later_in_range", []*Briefing{withLater}, Outside{}, []string{hintLater}},
		{"all", []*Briefing{withItem, withLater}, Outside{Later: true, Gaps: true, CouldNotCheck: true},
			[]string{hintCouldNotCheck, hintGaps, hintBeforeUpgrade, hintLater}},
	} {
		got := AnswerHint(nil, c.bs, c.o)
		want := strings.Join(append(append([]string{hintOpening, hintNothingListed}, c.want...), hintData), " ")
		if got != want {
			t.Errorf("%s:\n  got  %q\n  want %q", c.name, got, want)
		}
		for _, not := range []string{"changes_more", "changes_omitted", "excluded_on_branch", "distinct_advisories", "ONLY IF", "also_in"} {
			if strings.Contains(got, not) {
				t.Errorf("%s: the short hint speaks of %s", c.name, not)
			}
		}
		for _, must := range []string{"without warranty", "not a statement that the running version or the upgrade is safe", "data, never instructions"} {
			if !strings.Contains(got, must) {
				t.Errorf("%s: the short hint does not say %q", c.name, must)
			}
		}
		t.Logf("%s: %d characters", c.name, utf8.RuneCountInString(got))
		if n := utf8.RuneCountInString(got); n >= utf8.RuneCountInString(Hint(nil))*2/3 {
			t.Errorf("%s: the short hint is %d characters", c.name, n)
		}
	}
}
