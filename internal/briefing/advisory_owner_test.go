package briefing

// advisory_owner (1.3.0): whose advisory a security change cites, passed on
// from /v2 into changes and changes_more as it came — present when /v2 sends
// it (null included), absent when /v2 does not — and nothing else of the
// briefing moves with it.
// (The owner, 2026-11-28 — docs/eval/mcp-field-review-2026-11-29/plan.md in
// the ratatosk app repository: containerd v2.2.10's 15 Go standard library
// fixes filled a field agent's "could not verify".)

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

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
// built without, the owner aside.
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
