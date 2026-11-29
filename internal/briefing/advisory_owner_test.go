package briefing

// advisory_owner (1.3.0): whose advisory a security change cites, passed on
// from /v2 into changes and changes_more as it came — present when /v2 sends
// it (null included), absent when /v2 does not; an entry whose also_in names
// backports carries their values and its own put together (foldOwners) — and
// nothing else of the briefing moves with it.
// (The owner, 2026-11-28 — docs/eval/mcp-field-review-2026-11-29/plan.md in
// the ratatosk app repository: containerd v2.2.10's 15 Go standard library
// fixes filled a field agent's "could not verify".)

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/basphere/ratatosk-mcp/internal/advisory"
	"github.com/basphere/ratatosk-mcp/internal/release"
	"github.com/basphere/ratatosk-mcp/internal/upstream/upstreamtest"
)

// ownerDoc is one release whose changes carry each form /v2 can send: the
// three values, null, and no field — on a security change without advisory
// ids, on one from a server older than the field, and on a non-security
// change. s7 and s8 cite the same advisory in one release, s8 folded under s7
// with an owner of its own.
func ownerDoc(t *testing.T) *release.Doc {
	t.Helper()
	ch := func(id, kind, advs, owner string) string {
		c := `{"id":"etcd@v1.2.1#` + id + `","kind":"` + kind + `","title":"t ` + id + `","body":null,`
		if kind == "security" {
			c += `"severity":null,"advisories":` + advs + `,`
		} else if advs != "" {
			c += `"advisories":` + advs + `,`
		}
		if owner != "" {
			c += `"advisory_owner":` + owner + `,`
		}
		return c + `"affects":{"text":"","status":"not_stated"},"evidence":[],"later":[]}`
	}
	changes := "[" + ch("s1", "security", `["CVE-2026-0001"]`, `"this_project"`) + "," +
		ch("s2", "security", `["CVE-2026-0002"]`, `"dependency"`) + "," +
		ch("s3", "security", `["CVE-2026-0003","CVE-2026-0033"]`, `"mixed"`) + "," +
		ch("s4", "security", `["CVE-2026-0004"]`, `null`) + "," +
		ch("s5", "security", `[]`, "") + "," +
		ch("s6", "security", `["CVE-2026-0006"]`, "") + "," +
		ch("s7", "security", `["CVE-2026-0007"]`, `"this_project"`) + "," +
		ch("s8", "security", `["CVE-2026-0007"]`, `"dependency"`) + "," +
		ch("f1", "important_fixes", `["CVE-2026-0009"]`, `"dependency"`) + "]"
	d, err := release.Parse([]byte(upstreamtest.Doc("v1.2.1", "", "", changes, "")))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// ownersIn reads advisory_owner of every entry of a JSON list, as a client
// gets it: the raw value, or "absent".
func ownersIn(t *testing.T, list any) map[string]string {
	t.Helper()
	b, _ := json.Marshal(list)
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		var id string
		json.Unmarshal(e["id"], &id)
		out[id] = "absent"
		if v, ok := e["advisory_owner"]; ok {
			out[id] = string(v)
		}
	}
	return out
}

func TestBriefingCarriesAdvisoryOwnerAsV2SendsIt(t *testing.T) {
	want := map[string]string{
		"etcd@v1.2.1#s1": `"this_project"`, "etcd@v1.2.1#s2": `"dependency"`, "etcd@v1.2.1#s3": `"mixed"`,
		"etcd@v1.2.1#s4": `null`,
		"etcd@v1.2.1#s5": "absent", // no advisory id: /v2 sends no owner
		"etcd@v1.2.1#s6": "absent", // a server older than the field
		"etcd@v1.2.1#s7": `"this_project"`,
		"etcd@v1.2.1#s8": `"dependency"`, // folded under s7, on its own line with its own value
		"etcd@v1.2.1#f1": "absent",       // not a security change: never carried
	}
	// Caps lifted, every change but the folded s8 has its entry in changes;
	// with a cap of one per kind, all but one per kind are lines of changes_more.
	restore := withCaps(1 << 30)
	all, _ := Build([]*release.Doc{ownerDoc(t)}, nil, nil)
	restore()
	restore = withCaps(1)
	capped, _ := Build([]*release.Doc{ownerDoc(t)}, nil, nil)
	restore()

	inChanges := ownersIn(t, all.Changes)
	if len(inChanges) != 8 || len(all.ChangesMore) != 1 || all.ChangesMore[0].ID != "etcd@v1.2.1#s8" {
		t.Fatalf("changes %v, changes_more %+v: want eight entries and s8 folded", inChanges, all.ChangesMore)
	}
	inMore := ownersIn(t, capped.ChangesMore)
	if len(capped.Changes) != 2 || len(inMore) != 7 {
		t.Fatalf("with a cap of one: %d entries, %d lines", len(capped.Changes), len(inMore))
	}
	for id, w := range want {
		got, ok := inChanges[id]
		if !ok {
			got, ok = ownersIn(t, all.ChangesMore)[id]
		}
		if !ok || got != w {
			t.Errorf("changes: %s advisory_owner %s, want %s", id, got, w)
		}
		if got, ok := inMore[id]; ok && got != w {
			t.Errorf("changes_more: %s advisory_owner %s, want %s", id, got, w)
		}
	}
	// Each form reaches a line of changes_more at least once.
	seen := map[string]bool{}
	for _, v := range inMore {
		seen[v] = true
	}
	for _, v := range []string{`"this_project"`, `"dependency"`, `"mixed"`, `null`, "absent"} {
		if !seen[v] {
			t.Errorf("no line of changes_more carries %s: %v", v, inMore)
		}
	}
}

// advisory_owner moves nothing else: on the recorded ranges, with an owner on
// every security change, the briefing — entries, also_in, folding, settled
// and excluded_on_branch, changes_omitted, distinct_advisories — is the one
// built without, the owner and the split of the ungraded advisories it makes
// (summary.distinct_advisories.ungraded_why) aside. The split adds up to
// ungraded, and is not there without an owner.
func TestAdvisoryOwnerMovesNothingElse(t *testing.T) {
	owners := []string{`"this_project"`, `"dependency"`, `"mixed"`, `null`}
	for _, r := range loadRanges(t) {
		for _, m := range rangeModes(r.docs) {
			with := make([]*release.Doc, len(m.docs))
			n := 0
			for i, d := range m.docs {
				dd := *d
				dd.Changes = slices.Clone(d.Changes)
				for j := range dd.Changes {
					if dd.Changes[j].Kind == "security" && len(dd.Changes[j].Advisories) > 0 {
						dd.Changes[j].AdvisoryOwner = json.RawMessage(owners[n%len(owners)])
						n++
					}
				}
				with[i] = &dd
			}
			for _, caps := range []int{0, 1 << 30} {
				restore := withCaps(caps)
				plain, plainSettled := Build(m.docs, m.fixed, m.running)
				owned, ownedSettled := Build(with, m.fixed, m.running)
				restore()
				carried := 0
				for i := range owned.Changes {
					if owned.Changes[i].AdvisoryOwner != nil {
						carried++
					}
					owned.Changes[i].AdvisoryOwner = nil
				}
				for i := range owned.ChangesMore {
					if owned.ChangesMore[i].AdvisoryOwner != nil {
						carried++
					}
					owned.ChangesMore[i].AdvisoryOwner = nil
				}
				why := owned.Summary.DistinctAdvisories.UngradedWhy
				if got, want := why.DependencyOwned+why.NoGradeFound, owned.Summary.DistinctAdvisories.Ungraded; got != want {
					t.Errorf("%s %s caps %d: ungraded_why adds up to %d, ungraded is %d", r.name, m.name, caps, got, want)
				}
				if plain.Summary.DistinctAdvisories.UngradedWhy != (advisory.UngradedWhy{}) {
					t.Errorf("%s %s caps %d: ungraded_why without an owner: %+v", r.name, m.name, caps, plain.Summary.DistinctAdvisories.UngradedWhy)
				}
				owned.Summary.DistinctAdvisories.UngradedWhy = advisory.UngradedWhy{}
				if n > 0 && carried == 0 {
					t.Errorf("%s %s caps %d: no entry carries the owner given to %d changes", r.name, m.name, caps, n)
				}
				if plainSettled != ownedSettled || !reflect.DeepEqual(plain, owned) {
					t.Errorf("%s %s caps %d: the briefing moved with advisory_owner", r.name, m.name, caps)
				}
			}
		}
	}
}

// foldedOwnerGroups are security changes on three releases of three branches
// (v1.2.1, v1.3.1, v1.4.1, oldest first), one advisory per group: a change of
// v1.3.1 or v1.4.1 is a backport of the group's v1.2.1 change, named in its
// entry's also_in. owners is what /v2 sends on each release — the raw value,
// "" for no field, "-" for no change of that group there — and want the
// entry's advisory_owner as a client reads it. v1.2.1 also has s2, a second
// change on s's advisory with "this_project": folded under s1, it has its own
// line and is not read into s1's value.
var foldedOwnerGroups = []struct {
	g      string
	owners [3]string
	want   string
}{
	{"a", [3]string{`null`, `"dependency"`, "-"}, `"dependency"`},      // null gives way to a value
	{"b", [3]string{`"this_project"`, `"dependency"`, "-"}, `"mixed"`}, // two different values
	{"c", [3]string{`null`, `null`, `null`}, `null`},                   // only null
	{"d", [3]string{"", "", ""}, "absent"},                             // no field anywhere
	{"e", [3]string{`"dependency"`, "-", "-"}, `"dependency"`},         // not folded: as /v2 sent it
	{"f", [3]string{`null`, "-", "-"}, `null`},                         // not folded
	{"g", [3]string{"", `"this_project"`, "-"}, `"this_project"`},      // a field on the backport only
	{"h", [3]string{"", `null`, "-"}, `null`},
	{"i", [3]string{`"mixed"`, `"this_project"`, "-"}, `"mixed"`},
	{"j", [3]string{`null`, `"dependency"`, `"dependency"`}, `"dependency"`},
	{"k", [3]string{`"dependency"`, `"both"`, "-"}, `"dependency"`}, // a word not known: v1.2.1's value as it came
	{"l", [3]string{`"both"`, `"this_project"`, "-"}, `"both"`},
	{"m", [3]string{`null`, `7`, "-"}, `null`},
	{"s", [3]string{`"dependency"`, `"dependency"`, "-"}, `"dependency"`}, // s2 is not read
}

func foldedOwnerDocs(t *testing.T) []*release.Doc {
	t.Helper()
	ch := func(id, adv, owner string) string {
		c := `{"id":"` + id + `","kind":"security","title":"t ` + id + `","body":null,"severity":null,"advisories":["` + adv + `"],`
		if owner != "" {
			c += `"advisory_owner":` + owner + `,`
		}
		return c + `"affects":{"text":"","status":"not_stated"},"evidence":[],"later":[]}`
	}
	var docs []*release.Doc
	for r, ver := range []string{"v1.2.1", "v1.3.1", "v1.4.1"} {
		var cs []string
		for i, g := range foldedOwnerGroups {
			adv := fmt.Sprintf("CVE-2026-%04d", 100+i)
			if g.owners[r] != "-" {
				cs = append(cs, ch("etcd@"+ver+"#"+g.g+"1", adv, g.owners[r]))
			}
			if g.g == "s" && r == 0 {
				cs = append(cs, ch("etcd@v1.2.1#s2", adv, `"this_project"`))
			}
		}
		d, err := release.Parse([]byte(upstreamtest.Doc(ver, "", "", "["+strings.Join(cs, ",")+"]", "")))
		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, d)
	}
	return docs
}

// An entry that stands for backports (also_in) carries their advisory_owner
// and its own put together, in changes and on its line of changes_more; an
// entry that stands for none carries its own as /v2 sent it; and nothing else
// of the briefing moves (the owner, 2026-11-29: on ratatosk.io's data that
// day, 35 of 354 advisory groups on two or more releases were null on some
// releases and a value on others).
func TestBackportEntryPutsItsOwnersTogether(t *testing.T) {
	docs := foldedOwnerDocs(t)
	restore := withCaps(1 << 30)
	all, _ := Build(docs, nil, nil)
	restore()
	restore = withCaps(1)
	capped, _ := Build(docs, nil, nil)
	restore()

	inChanges, inMore := ownersIn(t, all.Changes), ownersIn(t, all.ChangesMore)
	if len(inChanges) != len(foldedOwnerGroups) || len(inMore) != 1 || inMore["etcd@v1.2.1#s2"] != `"this_project"` {
		t.Fatalf("changes %v, changes_more %v: want one entry per group, and s2 on its line with its own value", inChanges, inMore)
	}
	if len(capped.Changes) != 1 || len(capped.ChangesMore) != len(foldedOwnerGroups) {
		t.Fatalf("with a cap of one: %d entries, %d lines", len(capped.Changes), len(capped.ChangesMore))
	}
	inCapped := ownersIn(t, capped.Changes)
	maps.Copy(inCapped, ownersIn(t, capped.ChangesMore))
	alsoIn := map[string]int{}
	for _, c := range all.Changes {
		alsoIn[c.ID] = len(c.AlsoIn)
	}
	for _, g := range foldedOwnerGroups {
		id := "etcd@v1.2.1#" + g.g + "1"
		backports := 0
		for _, o := range g.owners[1:] {
			if o != "-" {
				backports++
			}
		}
		if alsoIn[id] != backports {
			t.Errorf("%s: also_in names %d releases, want %d", id, alsoIn[id], backports)
		}
		if got := inChanges[id]; got != g.want {
			t.Errorf("changes: %s advisory_owner %s, want %s", id, got, g.want)
		}
		if got := inCapped[id]; got != g.want {
			t.Errorf("with a cap of one: %s advisory_owner %s, want %s", id, got, g.want)
		}
	}
	if got := inCapped["etcd@v1.2.1#s2"]; got != `"this_project"` {
		t.Errorf("with a cap of one: s2 advisory_owner %s, want its own", got)
	}

	// The same releases with no owner anywhere build the same briefing, the
	// owner and the split it makes of the ungraded advisories aside.
	plainDocs := make([]*release.Doc, len(docs))
	for i, d := range docs {
		dd := *d
		dd.Changes = slices.Clone(d.Changes)
		for j := range dd.Changes {
			dd.Changes[j].AdvisoryOwner = nil
		}
		plainDocs[i] = &dd
	}
	for _, caps := range []int{1, 1 << 30} {
		restore := withCaps(caps)
		plain, plainSettled := Build(plainDocs, nil, nil)
		owned, ownedSettled := Build(docs, nil, nil)
		restore()
		for i := range owned.Changes {
			owned.Changes[i].AdvisoryOwner = nil
		}
		for i := range owned.ChangesMore {
			owned.ChangesMore[i].AdvisoryOwner = nil
		}
		owned.Summary.DistinctAdvisories.UngradedWhy = advisory.UngradedWhy{}
		if plainSettled != ownedSettled || !reflect.DeepEqual(plain, owned) {
			t.Errorf("caps %d: the briefing moved with advisory_owner", caps)
		}
	}
}
