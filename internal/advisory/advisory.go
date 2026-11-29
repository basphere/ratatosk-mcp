// Package advisory counts how many different advisories a range fixes:
// summary.distinct_advisories (1.1.0).
//
// Why this exists (an outside agent's field report, 2026-11-18):
// summary.counts and summary.warnings add up every release in range, and a
// project ships one fix on several release lines, so Argo CD v2.10.7 → v3.6.1
// said 15 critical where five advisories are critical, and the agent passed 15
// on. This counts each advisory once. It changes nothing else in a briefing:
// which changes are listed, and how they are grouped into also_in, is the
// 1.0.0 rule (whole id sets, as the briefing groups them) — a draft that also
// grouped by shared ids answered less than 1.0.0 on live ranges and was taken
// out (2026-11-18).
//
// What links ids into one advisory: two ids cited together by a security
// change that names at most one id per family (one CVE, one GHSA, ...) — an
// advisory and its aliases. Links chain: a CVE linked to a GHSA on one release
// and that GHSA linked to a GO id on another make one advisory of all three.
// A change that cites two ids of one family names several advisories, and its
// ids are not linked: Argo CD v3.3.15 carries a card "Eight Argo CD security
// flaws fixed" citing eight GHSAs next to a card for each of them. Linked
// through it, the eight would have been counted as one advisory.
//
// An advisory never holds two ids of one family. When the links of a range
// would make such a group, the cards disagree about which ids belong together
// and nothing here can tell which card is wrong, so none of that group's links
// is used: each of its ids counts on its own. Envoy v1.39.0 has two cards
// citing [CVE-2026-48743, GHSA-p7c7-7c47-pwch], while six cards elsewhere pair
// that CVE with GHSA-8phg-2h2q-jgxf (headers-only Content-Length) and
// GHSA-p7c7 is the HTTP/3 QPACK fix; chained, the three ids were counted as
// one advisory (independent review, 2026-11-18). The rule decides per group,
// after every link of the range is known, so it does not depend on the order
// the releases are read in. Its cost is the other way round: an advisory whose
// ids sit in a disputed group is counted once per id (envoy: three where there
// are two). Overcounting is the side to err on — a count that merges two
// advisories hides a fix.
//
// Only ids in the advisory families the ratatosk worker recognises (its
// reader.advisoryPattern) take part. Anything else in advisories is not an
// advisory id and links nothing.
//
// It is a package of its own so the briefing sees only the count: which ids
// name one advisory, and how a disputed group is undone, stays in here. It
// reads release documents (internal/release) and nothing else — no client,
// no network.
package advisory

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/basphere/ratatosk-mcp/internal/release"
)

// advisoryIDRe is one whole advisory id: GHSA, CVE, GO, RUSTSEC or PYSEC,
// matched as the worker matches them (apps/worker/internal/reader in the
// ratatosk app repository).
var advisoryIDRe = regexp.MustCompile(`(?i)^(?:GHSA(?:-[23456789cfghjmpqrvwx]{4}){3}|CVE-\d{4}-\d{4,7}|GO-\d{4}-\d{4,}|RUSTSEC-\d{4}-\d{4,}|PYSEC-\d{4}-\d+)$`)

// NormID is the form ids are compared in: upper case, no surrounding space
// (the briefing has always compared ids this way). Exported for the
// briefing's recorded-range tests, which build the running branch's fixed
// set with it; a copy of the rule in the test would not follow a change here.
func NormID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}

// RecognisedIDs returns the advisory ids among ids, normalised, sorted and
// without repeats. Exported for the briefing's tests, which cut recorded
// ranges down to the changes this package links; a copy of the families in
// the test would not follow a change here.
func RecognisedIDs(ids []string) []string {
	var out []string
	for _, id := range ids {
		if n := NormID(id); advisoryIDRe.MatchString(n) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// idFamily is the family of a normalised advisory id: CVE, GHSA, GO, ...
func idFamily(id string) string {
	fam, _, _ := strings.Cut(id, "-")
	return fam
}

// namesOneAdvisory says a change's recognised ids are one advisory under its
// names: at most one id per family.
func namesOneAdvisory(ids []string) bool {
	seen := map[string]bool{}
	for _, id := range ids {
		fam := idFamily(id)
		if seen[fam] {
			return false
		}
		seen[fam] = true
	}
	return true
}

// Index maps every recognised id cited by the security changes of a
// range to the advisory it names (a union-find over the links above). The
// root of each advisory is its smallest id, so keys do not depend on the order
// the releases were read in.
type Index struct {
	parent map[string]string
}

// NewIndex links the ids the security changes of docs cite (see the package
// comment). It reads the whole range before it decides anything.
func NewIndex(docs []*release.Doc) *Index {
	ix := &Index{parent: map[string]string{}}
	for _, d := range docs {
		for _, c := range d.Changes {
			if c.Kind != "security" {
				continue
			}
			ids := RecognisedIDs(c.Advisories)
			if len(ids) > 1 && namesOneAdvisory(ids) {
				for _, id := range ids[1:] {
					ix.union(ids[0], id)
				}
			}
		}
	}
	ix.dropDisputed()
	return ix
}

// dropDisputed unlinks every group that holds two ids of one family (see the
// file comment): all of its ids become advisories of their own. A group is
// judged whole, once every link is in, so the outcome is the same whatever
// order the links arrived in.
func (ix *Index) dropDisputed() {
	type famOf struct{ root, fam string }
	first := map[famOf]string{}
	disputed := map[string]bool{}
	roots := make(map[string]string, len(ix.parent))
	for id := range ix.parent {
		r := ix.find(id)
		roots[id] = r
		k := famOf{r, idFamily(id)}
		if f, ok := first[k]; ok && f != id {
			disputed[r] = true
		} else {
			first[k] = id
		}
	}
	for id, r := range roots {
		if disputed[r] {
			ix.parent[id] = id
		}
	}
}

func (ix *Index) find(id string) string {
	p, ok := ix.parent[id]
	if !ok || p == id {
		return id
	}
	r := ix.find(p)
	ix.parent[id] = r
	return r
}

func (ix *Index) union(a, b string) {
	ra, rb := ix.find(a), ix.find(b)
	if ra == rb {
		return
	}
	if rb < ra {
		ra, rb = rb, ra
	}
	ix.parent[ra] = ra
	ix.parent[rb] = ra
}

// Advisories names the advisories a change cites, one root id each, sorted.
// nil when it cites no recognised id.
func (ix *Index) Advisories(ids []string) []string {
	rec := RecognisedIDs(ids)
	if len(rec) == 0 {
		return nil
	}
	out := make([]string, len(rec))
	for i, id := range rec {
		out[i] = ix.find(id)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// Counts counts the advisories a range's security changes cite,
// each once, by grade.
type Counts struct {
	Total    int `json:"total"`
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	// Ungraded counts advisories no citing change carries a grade for — the
	// same null as severity.
	Ungraded int `json:"ungraded"`
	// UngradedWhy splits Ungraded by why the grade is missing (1.3.0). Left
	// out when Ungraded is 0, and when /v2 sent advisory_owner on no change
	// that cites a counted advisory (a server from before the field): the
	// split is not made up.
	UngradedWhy UngradedWhy `json:"ungraded_why,omitzero"`
}

// UngradedWhy is why the ungraded advisories carry no grade; the two add up
// to Counts.Ungraded.
//
// Why (2026-11-29, docs/eval/mcp-hint-severity-2026-11-29 in the ratatosk app
// repository): containerd v2.2.9 to v2.2.10 answers "ungraded 15", 13 of them
// a dependency's and 2 not found. With the one number, 0 of 6 agent answers
// told the two apart in their opening summary and 3 said all 15 were "not
// found", whichever sentence the hint carried; with the two numbers and no
// word added, 4 of 6 told them apart and none said "not found" of all.
type UngradedWhy struct {
	// DependencyOwned: every change citing the advisory says advisory_owner
	// "dependency", so severity is null on purpose — the grade is the
	// dependency's, and this server carries only the project's own.
	DependencyOwned int `json:"dependency_owned"`
	// NoGradeFound: the others — no grade was found in what was read.
	NoGradeFound int `json:"no_grade_found"`
}

// Owner is what a security change says of whose advisory it cites, as far as
// the count needs it.
type Owner int

const (
	// OwnerNotSent: /v2 sent no advisory_owner on the change.
	OwnerNotSent Owner = iota
	// OwnerDependency: advisory_owner "dependency".
	OwnerDependency
	// OwnerOther: "this_project", "mixed", null (not known) or any other value.
	OwnerOther
)

// Tally collects the security changes of a range for Counts.
//
// An advisory's grade is the highest grade of the changes that cite it alone.
// A change citing several advisories carries the highest of their grades (the
// eight-advisory card is critical because four of the eight are), so it says
// nothing about each one; its grade is used only when no change citing the
// advisory alone carries a grade — none cites it alone, or those that do are
// ungraded — and then it is the highest grade of those several-advisory
// changes. Taken for every advisory it cites, Argo CD's range would count
// nine critical advisories where five are. Until the final review
// (2026-11-18) an advisory cited alone without a grade stayed ungraded even
// when a several-advisory card graded it; ungraded says no grade was found,
// and one was.
type Tally struct {
	seen        map[string]bool
	aloneGrade  map[string]int  // highest grade of the changes citing it alone
	sharedGrade map[string]int  // highest grade of the changes citing it with others
	notDep      map[string]bool // cited by a change that does not say advisory_owner "dependency"
	ownerSent   bool            // /v2 sent advisory_owner on a change citing a counted advisory
}

// NewTally starts an empty count.
func NewTally() *Tally {
	return &Tally{seen: map[string]bool{}, aloneGrade: map[string]int{}, sharedGrade: map[string]int{}, notDep: map[string]bool{}}
}

// Add records one security change. cited are the advisories it cites and
// counted those of them the count takes (both from [Index.Advisories]):
// whether the change cites an advisory alone is decided by cited. Decided by
// what was left after the running branch's fixed ids were taken out, a
// critical card citing a fixed CVE beside another gave that other one critical
// as its own grade, over a card citing it alone as medium (independent review,
// 2026-11-21).
//
// A change that cites no recognised advisory id is a security change with no
// advisory id, and is not counted: a value such as "OSV-2026-1" or "N/A" is no
// more an advisory alone than it is next to a CVE, where it was always ignored
// (until the final review, 2026-11-18, it counted when it stood alone; on the
// seven live ranges of that day no count moved).
//
// owner is the change's advisory_owner (see [Counts.UngradedWhy]).
func (t *Tally) Add(cited, counted []string, severity *string, owner Owner) {
	g := 0
	if severity != nil {
		g = GradeRank(*severity)
	}
	for _, a := range counted {
		t.seen[a] = true
		if owner != OwnerDependency {
			t.notDep[a] = true
		}
		if owner != OwnerNotSent {
			t.ownerSent = true
		}
		if len(cited) == 1 {
			t.aloneGrade[a] = max(t.aloneGrade[a], g)
		} else {
			t.sharedGrade[a] = max(t.sharedGrade[a], g)
		}
	}
}

// Counts is the count by grade, each advisory once.
func (t *Tally) Counts() Counts {
	var out Counts
	for a := range t.seen {
		g := t.aloneGrade[a]
		if g == 0 {
			g = t.sharedGrade[a]
		}
		out.Total++
		switch g {
		case 4:
			out.Critical++
		case 3:
			out.High++
		case 2:
			out.Medium++
		case 1:
			out.Low++
		default:
			out.Ungraded++
			switch {
			case !t.ownerSent:
			case t.notDep[a]:
				out.UngradedWhy.NoGradeFound++
			default:
				out.UngradedWhy.DependencyOwned++
			}
		}
	}
	return out
}

// GradeRank ranks a severity grade given as text, critical 4 to low 1, 0 for
// none or anything else (the 1.0.0 comparison: case folded, nothing
// trimmed).
func GradeRank(g string) int {
	switch strings.ToLower(g) {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium", "moderate":
		return 2
	case "low":
		return 1
	}
	return 0
}
