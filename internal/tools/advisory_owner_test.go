package tools

// advisory_owner (1.3.0) through the tools: a briefing — check_stack and
// check_upgrade with detail:"brief", and a step's next — carries /v2's value on
// changes and changes_more, null included (an entry with also_in: its changes'
// values put together, briefing.foldOwners), and nothing where /v2 sends none (a
// server from before the field); a route's steps do not carry it (the owner,
// 2026-11-28: widening a route's lines waits for a measurement); get_release
// passes it on as /v2 sent it, whole or in part.
// (docs/eval/mcp-field-review-2026-11-29/plan.md in the ratatosk app
// repository.)

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/basphere/ratatosk-mcp/internal/upstream/upstreamtest"
)

// ownedEtcd is the etcd history with an owner on its security changes, as a
// /v2 that sends the field answers: GHSA-aaaa a dependency's on v3.5.31 and
// this project's on v3.6.7, GHSA-bbbb not known (null) on v3.6.8. v3.5.31
// carries a second change on GHSA-aaaa, folded under the first into a line of
// changes_more, with an owner of its own ("mixed"). The breaking change has
// none, as /v2 sends none there.
func ownedEtcd(t *testing.T) *upstreamtest.Fake {
	t.Helper()
	f := upstreamtest.NewEtcd()
	owned := func(v, adv, owner string) {
		was := f.Docs[v]
		f.Docs[v] = strings.Replace(was, `"advisories":["`+adv+`"],`, `"advisories":["`+adv+`"],"advisory_owner":`+owner+`,`, 1)
		if f.Docs[v] == was {
			t.Fatalf("%s has no %s change", v, adv)
		}
	}
	owned("v3.5.31", "GHSA-aaaa", `"dependency"`)
	owned("v3.6.7", "GHSA-aaaa", `"this_project"`)
	owned("v3.6.8", "GHSA-bbbb", `null`)
	sibling := `{"id":"etcd@v3.5.31#a2","kind":"security","title":"fix GHSA-aaaa again","body":null,"severity":null,"advisories":["GHSA-aaaa"],` +
		`"advisory_owner":"mixed","affects":{"text":"gRPC listener","status":"stated"},"also_required":null,"security_unclear":false,"silent_failure":false,"workaround":null,"regression_since":null,"evidence":[],"later":[]}`
	f.Docs["v3.5.31"] = strings.Replace(f.Docs["v3.5.31"], `"later":[]}]`, `"later":[]},`+sibling+`]`, 1)
	if !strings.Contains(f.Docs["v3.5.31"], "#a2") {
		t.Fatal("the sibling was not added")
	}
	return f
}

// owners reads advisory_owner of each entry under key in an answer's JSON
// (changes or changes_more): the raw value, or "absent".
func owners(t *testing.T, raw json.RawMessage) map[string]string {
	t.Helper()
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("%v: %s", err, raw)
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

func TestBriefingsCarryAdvisoryOwnerAndRoutesDoNot(t *testing.T) {
	f := ownedEtcd(t)
	h := withAPI(t, httptest.NewServer(f.Handler(t)))
	call := func(c func(h *handlers) (*mcp.CallToolResult, any, error)) string {
		t.Helper()
		res, _, err := c(h)
		if err != nil || res.IsError {
			t.Fatalf("%v %+v", err, res)
		}
		return res.Content[0].(*mcp.TextContent).Text
	}

	// check_upgrade v3.5.30 → v3.6.8: GHSA-aaaa's entry (v3.5.31, also_in
	// v3.6.7) carries v3.5.31's and v3.6.7's values put together, "dependency"
	// and "this_project" → "mixed"; the folded sibling its own on its line;
	// GHSA-bbbb is excluded on the branch; the breaking change has none.
	up := call(upgradeCall(checkUpgradeArgs{Project: "etcd", From: "v3.5.30", Detail: "brief"}))
	var ua map[string]json.RawMessage
	json.Unmarshal([]byte(up), &ua)
	if got := owners(t, ua["changes"]); got["etcd@v3.5.31#a"] != `"mixed"` || got["etcd@v3.6.7#k"] != "absent" {
		t.Errorf("check_upgrade changes: %v", got)
	}
	if got := owners(t, ua["changes_more"]); got["etcd@v3.5.31#a2"] != `"mixed"` {
		t.Errorf("check_upgrade changes_more: %v", got)
	}

	// check_stack brief, one component per branch: null is carried as null.
	st := call(stackCall(checkStackArgs{Components: []stackComponent{{Project: "etcd", Version: "v3.5.30"}, {Project: "etcd", Version: "v3.6.7"}}, Detail: "brief"}))
	var sa struct {
		Components []map[string]json.RawMessage `json:"components"`
	}
	json.Unmarshal([]byte(st), &sa)
	if len(sa.Components) != 2 {
		t.Fatalf("components: %s", st)
	}
	if got := owners(t, sa.Components[0]["changes"]); got["etcd@v3.5.31#a"] != `"mixed"` {
		t.Errorf("check_stack v3.5.30 changes: %v", got)
	}
	if got := owners(t, sa.Components[0]["changes_more"]); got["etcd@v3.5.31#a2"] != `"mixed"` {
		t.Errorf("check_stack v3.5.30 changes_more: %v", got)
	}
	if got := owners(t, sa.Components[1]["changes"]); got["etcd@v3.6.8#b"] != `null` {
		t.Errorf("check_stack v3.6.7 changes: %v", got)
	}

	// A route names changes by title only: no owner on its steps. Its step's
	// next is a briefing again, and carries it.
	for name, text := range map[string]string{
		"check_upgrade": call(upgradeCall(checkUpgradeArgs{Project: "etcd", From: "v3.5.30"})),
		"check_stack":   call(stackCall(checkStackArgs{Components: []stackComponent{{Project: "etcd", Version: "v3.5.30"}}})),
	} {
		if !strings.Contains(text, `"steps":[`) || strings.Contains(text, "advisory_owner") {
			t.Errorf("%s route: %.400s", name, text)
		}
		var steps []upgradeStep
		if name == "check_upgrade" {
			topField(t, text, "steps", &steps)
		} else {
			var comps []json.RawMessage
			topField(t, text, "components", &comps)
			topField(t, string(comps[0]), "steps", &steps)
		}
		args, _ := json.Marshal(steps[0].Next.Arguments)
		var next string
		if name == "check_upgrade" {
			var a checkUpgradeArgs
			json.Unmarshal(args, &a)
			next = call(upgradeCall(a))
		} else {
			var a checkStackArgs
			json.Unmarshal(args, &a)
			next = call(stackCall(a))
		}
		if !strings.Contains(next, `"advisory_owner":"dependency"`) {
			t.Errorf("%s step 3.5's next: %.600s", name, next)
		}
	}

	// get_release passes /v2's change on as it came, whole or in part.
	for _, a := range []getReleaseArgs{
		{Project: "etcd", Version: "v3.6.8"},
		{Project: "etcd", Version: "v3.6.8", Kinds: stringList{"security"}},
		{Project: "etcd", Version: "v3.6.8", Changes: stringList{"etcd@v3.6.8#b"}},
		{Project: "etcd", Changes: stringList{"etcd@v3.6.8#b"}},
	} {
		if text := call(func(h *handlers) (*mcp.CallToolResult, any, error) {
			return h.getReleaseTool(context.Background(), nil, a)
		}); !strings.Contains(text, `"advisories":["GHSA-bbbb"],"advisory_owner":null,`) {
			t.Errorf("get_release %+v: %.400s", a, text)
		}
	}
}

// A /v2 from before the field sends none, and no briefing makes one up. (The
// hint names the field in a sentence, so the test looks for the field itself.)
func TestBriefingsCarryNoAdvisoryOwnerAnOlderServerDidNotSend(t *testing.T) {
	for name, call := range map[string]func(h *handlers) (*mcp.CallToolResult, any, error){
		"check_upgrade brief": upgradeCall(checkUpgradeArgs{Project: "etcd", From: "v3.5.30", Detail: "brief"}),
		"check_stack brief":   stackCall(checkStackArgs{Components: []stackComponent{{Project: "etcd", Version: "v3.6.7"}}, Detail: "brief"}),
	} {
		if text := etcdAnswer(t, call); !strings.Contains(text, `"kind":"security"`) || strings.Contains(text, `"advisory_owner":`) {
			t.Errorf("%s: %.400s", name, text)
		}
	}
}
