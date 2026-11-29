package tools

// search against the three /v2/search answers it can meet (1.3.0): a server
// that takes project, limit and matches=1 (the target); one that takes them
// but whose index has no item ids, so it gives no matches (a rolled-back
// worker); and one that ignores them and answers q alone (a server before
// 2026-11-28, or one rolled back to it). Against the first the answer is passed
// on; against the others the checks in searchAnswer cut and count.
// (search-plan.md 5.6 and the plan review's B Q4, ratatosk app repository,
// docs/eval/mcp-field-review-2026-11-29/.)

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/basphere/ratatosk-mcp/internal/upstream/upstreamtest"
)

// searchRow is one /v2/search row; kind "release" is a release matched by its
// name, "dependency" one matched through a folded dependency line only.
// matches is the row's raw matches, "" for none.
func searchRow(project, ver, kind, matches string) string {
	m := fmt.Sprintf(`{"kind":%q,"title":"x"}`, kind)
	switch kind {
	case "release":
		m = `{"kind":"release","title":null}`
	case "dependency":
		m = `{"kind":"dependency_updates","title":null}`
	}
	row := fmt.Sprintf(`{"project":%q,"name":"x","version":%q,"counts":{},"warnings":{},"matched":%s`, project, ver, m)
	if matches != "" {
		row += `,"matches":` + matches
	}
	return row + "}"
}

func textRow(project, ver string) string {
	return fmt.Sprintf(`{"project":%q,"version":%q,"excerpt":"…"}`, project, ver)
}

// searchFake answers /v2/search with answer and the roster at /v2/projects,
// and records every request.
func searchFake(t *testing.T, answer string) (*upstreamtest.Fake, *handlers) {
	t.Helper()
	f := upstreamtest.NewEtcd()
	h := withAPI(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/search" {
			f.Record(r.URL.RequestURI())
			w.Write([]byte(answer))
			return
		}
		f.Handler(t)(w, r)
	})))
	return f, h
}

// searchOutRow is what the tests read of a row; matches is nil when the row
// has none.
type searchOutRow struct {
	Project string             `json:"project"`
	Version string             `json:"version"`
	Matches *[]json.RawMessage `json:"matches"`
}

type searchOut struct {
	NotComputed       *int           `json:"matches_not_computed"`
	Totals            map[string]int `json:"totals"`
	InAnalysis        []searchOutRow `json:"in_analysis"`
	InReleaseNotes    []searchOutRow `json:"in_release_notes"`
	InLinkedDocuments []searchOutRow `json:"in_linked_documents"`
}

func callSearch(t *testing.T, h *handlers, args searchArgs) (string, searchOut) {
	t.Helper()
	res, _, _ := h.searchTool(context.Background(), nil, args)
	text := res.Content[0].(*mcp.TextContent).Text
	if res.IsError {
		t.Fatalf("search %+v: %s", args, text)
	}
	var out searchOut
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatal(err)
	}
	return text, out
}

func searchRequests(f *upstreamtest.Fake) []string {
	var out []string
	for _, u := range f.Requests() {
		if strings.HasPrefix(u, "/v2/search") {
			out = append(out, u)
		}
	}
	return out
}

func warnLines(t *testing.T, logs []map[string]any) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range logs {
		if m["level"] == "WARN" || m["level"] == "ERROR" {
			out = append(out, m)
		}
	}
	return out
}

// The target: the server took the arguments. Its answer is passed on byte for
// byte, matches_not_computed (0) first, and nothing else is read.
func TestSearchPassesOnAnAnswerThatTookTheArguments(t *testing.T) {
	logs := captureLogs(t)
	answer := `{"query":"backendtlspolicy","totals":{"in_analysis":3,"in_release_notes":1,"in_linked_documents":0},"in_analysis":[` +
		searchRow("etcd", "v3.6.8", "release", `[]`) + "," +
		searchRow("etcd", "v3.6.7", "breaking", `[{"id":"etcd@v3.6.7#p","kind":"before_upgrade","title":"read first"},{"id":"etcd@v3.6.7#m0","kind":"breaking","title":null}]`) + "," +
		searchRow("etcd", "v3.6.6", "dependency", `[]`) +
		`],"in_release_notes":[` + textRow("etcd", "v3.6.5") + `],"in_linked_documents":[],"extra":{"kept":true}}`
	f, h := searchFake(t, answer)
	text, _ := callSearch(t, h, searchArgs{Q: "BackendTLSPolicy", Project: " Etcd "})
	if want := `{"matches_not_computed":0,` + answer[1:]; text != want {
		t.Errorf("the answer is not passed on as received:\n got %s\nwant %s", text, want)
	}
	if got := searchRequests(f); len(got) != 1 || got[0] != "/v2/search?limit=20&matches=1&project=etcd&q=BackendTLSPolicy" {
		t.Errorf("/v2/search requests %v", got)
	}
	for _, u := range f.Requests() {
		if strings.HasPrefix(u, "/v2/releases") {
			t.Errorf("read a release for matches: %s", u)
		}
	}
	if w := warnLines(t, logLines(t, logs)); len(w) != 0 {
		t.Errorf("a server that filtered the project was logged: %v", w)
	}

	res, _, _ := h.searchTool(context.Background(), nil, searchArgs{Q: "BackendTLSPolicy", Project: "argo-cd"})
	if text := res.Content[0].(*mcp.TextContent).Text; !res.IsError || !strings.Contains(text, "unknown project argo-cd") {
		t.Errorf("an unknown project: %s", text)
	}
}

// A server whose index has no item ids takes the arguments but gives no
// matches: every in_analysis release not matched by its name is counted, a
// release matched through a dependency line included (the server lists the
// items of such a release that match, when it can).
func TestSearchCountsReleasesTheServerGaveNoMatchesFor(t *testing.T) {
	logs := captureLogs(t)
	answer := `{"query":"tls","totals":{"in_analysis":4,"in_release_notes":0,"in_linked_documents":0},"in_analysis":[` +
		searchRow("etcd", "v3.6.8", "release", "") + "," +
		searchRow("etcd", "v3.6.7", "security", "") + "," +
		searchRow("etcd", "v3.6.6", "before_upgrade", "") + "," +
		searchRow("etcd", "v3.6.5", "dependency", "") +
		`],"in_release_notes":[],"in_linked_documents":[]}`
	_, h := searchFake(t, answer)
	text, out := callSearch(t, h, searchArgs{Q: "tls", Project: "etcd"})
	if out.NotComputed == nil || *out.NotComputed != 3 {
		t.Errorf("matches_not_computed %v, want 3: %s", out.NotComputed, text)
	}
	if out.Totals["in_analysis"] != 4 || len(out.InAnalysis) != 4 {
		t.Errorf("rows or totals changed: %s", text)
	}
	for _, r := range out.InAnalysis {
		if r.Matches != nil {
			t.Errorf("%s %s was given matches the server did not give", r.Project, r.Version)
		}
	}
	if w := warnLines(t, logLines(t, logs)); len(w) != 0 {
		t.Errorf("logged: %v", w)
	}
}

// oldServerAnswer is what /v2/search before 2026-11-28 answers whatever the
// arguments: every project, each group at its cap (200, 100, 100), no totals,
// no matches. Every third row is envoy's.
func oldServerAnswer() string {
	project := func(i int) string {
		if i%3 == 2 {
			return "envoy"
		}
		return "etcd"
	}
	var a, n, d []string
	for i := 0; i < 200; i++ {
		a = append(a, searchRow(project(i), fmt.Sprintf("v9.0.%d", i), "security", ""))
	}
	for i := 0; i < 100; i++ {
		n = append(n, textRow(project(i), fmt.Sprintf("v8.0.%d", i)))
		d = append(d, textRow(project(i), fmt.Sprintf("v7.0.%d", i)))
	}
	return `{"query":"tls","in_analysis":[` + strings.Join(a, ",") + `],"in_release_notes":[` + strings.Join(n, ",") +
		`],"in_linked_documents":[` + strings.Join(d, ",") + `]}`
}

// The new MCP on a server that ignores the new arguments, with limit at its
// default (the plan review's B Q4): 200 rows come back and 20 go out, with no
// totals, every one of them counted in matches_not_computed; without project
// nothing is dropped, and nothing is logged.
func TestSearchOnAServerThatIgnoresTheArguments(t *testing.T) {
	logs := captureLogs(t)
	f, h := searchFake(t, oldServerAnswer())
	text, out := callSearch(t, h, searchArgs{Q: "tls"})
	if got := searchRequests(f); len(got) != 1 || got[0] != "/v2/search?limit=20&matches=1&q=tls" {
		t.Errorf("/v2/search requests %v", got)
	}
	if len(out.InAnalysis) != 20 || len(out.InReleaseNotes) != 20 || len(out.InLinkedDocuments) != 20 {
		t.Errorf("groups of %d, %d, %d, want 20 each", len(out.InAnalysis), len(out.InReleaseNotes), len(out.InLinkedDocuments))
	}
	if out.InAnalysis[0].Version != "v9.0.0" || out.InAnalysis[19].Version != "v9.0.19" {
		t.Errorf("not the first 20 in the server's order: %s … %s", out.InAnalysis[0].Version, out.InAnalysis[19].Version)
	}
	if out.Totals != nil || strings.Contains(text, `"totals"`) {
		t.Errorf("totals appeared: %.200s", text)
	}
	if out.NotComputed == nil || *out.NotComputed != 20 {
		t.Errorf("matches_not_computed %v, want 20", out.NotComputed)
	}
	if w := warnLines(t, logLines(t, logs)); len(w) != 0 {
		t.Errorf("logged without a project to filter: %v", w)
	}

	_, out = callSearch(t, h, searchArgs{Q: "tls", Limit: 200})
	if len(out.InAnalysis) != 200 || len(out.InReleaseNotes) != 100 || *out.NotComputed != 200 {
		t.Errorf("limit 200: %d rows, %d notes, %d not computed", len(out.InAnalysis), len(out.InReleaseNotes), *out.NotComputed)
	}
}

// With project, the same server's rows of other projects are dropped before
// the cut, and that is logged once at WARN — with the count, and with neither
// the query nor the project.
func TestSearchDropsAndLogsWhatAServerFailedToFilter(t *testing.T) {
	logs := captureLogs(t)
	_, h := searchFake(t, oldServerAnswer())
	_, out := callSearch(t, h, searchArgs{Q: "tls", Project: "etcd", Limit: 50})
	for _, g := range [][]searchOutRow{out.InAnalysis, out.InReleaseNotes, out.InLinkedDocuments} {
		for _, r := range g {
			if r.Project != "etcd" {
				t.Fatalf("a row of %s was passed on", r.Project)
			}
		}
	}
	// etcd holds 134 of the 200 rows and 67 of each 100.
	if len(out.InAnalysis) != 50 || len(out.InReleaseNotes) != 50 || len(out.InLinkedDocuments) != 50 || *out.NotComputed != 50 {
		t.Errorf("groups of %d, %d, %d, %d not computed", len(out.InAnalysis), len(out.InReleaseNotes), len(out.InLinkedDocuments), *out.NotComputed)
	}
	w := warnLines(t, logLines(t, logs))
	if len(w) != 1 || w[0]["level"] != "WARN" || w[0]["upstream"] != "/v2/search" || w[0]["rows_dropped"] != float64(66+33+33) || w[0]["tool"] != "search" {
		t.Fatalf("want one WARN line naming /v2/search and 132 rows dropped, got %v", w)
	}
	if s := logs.String(); strings.Contains(s, "tls") || strings.Contains(s, "etcd") {
		t.Errorf("the request reached the log: %s", s)
	}
}

// A server that sends totals but did not filter the project counted every
// project: its totals go with the rows it was wrong about.
func TestSearchDropsTotalsCountedAcrossProjects(t *testing.T) {
	logs := captureLogs(t)
	answer := `{"query":"tls","totals":{"in_analysis":2,"in_release_notes":0,"in_linked_documents":0},"in_analysis":[` +
		searchRow("etcd", "v3.6.7", "security", `[]`) + "," + searchRow("envoy", "v1.38.0", "security", `[]`) +
		`],"in_release_notes":[],"in_linked_documents":[]}`
	_, h := searchFake(t, answer)
	text, out := callSearch(t, h, searchArgs{Q: "tls", Project: "etcd"})
	if out.Totals != nil || len(out.InAnalysis) != 1 || *out.NotComputed != 0 {
		t.Errorf("%s", text)
	}
	if w := warnLines(t, logLines(t, logs)); len(w) != 1 {
		t.Errorf("want one WARN line, got %v", w)
	}
}

// limit is 1–200; absent is 20, and a value outside is refused before
// anything is asked.
func TestSearchLimitArgument(t *testing.T) {
	f, h := searchFake(t, `{"query":"tls","in_analysis":[],"in_release_notes":[],"in_linked_documents":[]}`)
	for _, n := range []int{-1, 201, 1000} {
		res, _, _ := h.searchTool(context.Background(), nil, searchArgs{Q: "tls", Limit: n})
		if text := res.Content[0].(*mcp.TextContent).Text; !res.IsError || !strings.Contains(text, "limit must be 1–200 (default 20)") {
			t.Errorf("limit %d: %s", n, text)
		}
	}
	if got := searchRequests(f); len(got) != 0 {
		t.Errorf("a refused limit was sent: %v", got)
	}
	callSearch(t, h, searchArgs{Q: "tls", Limit: 1})
	callSearch(t, h, searchArgs{Q: "tls", Limit: 200})
	got := searchRequests(f)
	if len(got) != 2 || got[0] != "/v2/search?limit=1&matches=1&q=tls" || got[1] != "/v2/search?limit=200&matches=1&q=tls" {
		t.Errorf("/v2/search requests %v", got)
	}
}
