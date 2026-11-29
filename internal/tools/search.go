package tools

// search: the website's search, cut to one project and to limit results a
// group, with every matched item's id (1.3.0).
//
// Why: /v2/search named one matched item per release and took no project, so
// 1.2.0 filtered the project after the server's caps had cut the groups (tls
// with project istio kept 15 of its 29 releases, 2026-11-28) and read up to 8
// matched releases again to list their items, matching them its own way. Since
// 2026-11-28 /v2/search takes project (before the caps), limit and matches=1
// (every matched item's id, from the server's own index), so the server's
// answer is passed on and nothing is read again (search-plan.md, the owner's
// approval of 2026-11-28, in the ratatosk app repository:
// docs/eval/mcp-field-review-2026-11-29/).
//
// A server that predates those arguments ignores them and answers q alone, as
// does one rolled back to it. The answer is checked for that: rows of another
// project are dropped (and logged — a server that ignores project is a fault,
// and passing its rows on would answer for projects the caller did not ask
// about), each group is cut to limit, and in_analysis releases that carry no
// matches are counted in matches_not_computed.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/basphere/ratatosk-mcp/internal/logging"
	"github.com/basphere/ratatosk-mcp/internal/upstream"
)

// searchDef is search as a client lists it.
func searchDef() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search",
		Annotations: &mcp.ToolAnnotations{Title: "Search releases", ReadOnlyHint: true},
		Description: "Find releases by an advisory id (CVE-…, GHSA-…), a configuration flag, or text, as the " +
			"website's search does. q matches case-insensitively anywhere in the text, so a partial id finds the full " +
			"one. A complete advisory ID (CVE-2026-1234, GHSA-xxxx-xxxx-xxxx) matches only that ID. Three groups: in_analysis (a change or before-upgrade item matched, or the project name or version; " +
			"matched names its kind, release for the latter, and title), in_release_notes (the release notes matched; excerpt shows where) and " +
			"in_linked_documents (a document the notes link matched). in_analysis lists releases matched by project name " +
			"or version first, then releases matched through a change item, each set newest first; the other two groups " +
			"list releases newest first. project keeps one project's releases, before anything is cut. limit keeps the " +
			"first results of each group (default 20, at most 200; the server caps the groups at 200, 100 and 100). " +
			"totals, at the top, counts each group before the cut: a group shorter than its count was cut — raise limit " +
			"or narrow q. Each in_analysis release carries matches: every item of that release that matches q (id, kind, " +
			"title; up to 20, matches_omitted counts the rest); it is empty for a release matched by its name or version, " +
			"or only through a folded dependency line (matched kind dependency_updates, no title). matches_not_computed, " +
			"at the top, counts the in_analysis releases not matched by name or version that come without matches, " +
			"because the server could not list them; it is normally 0. q is 2–200 characters. Drill in with get_release(project, version, " +
			"changes:[id, …]) for the matched items' body and evidence. " + DataNote,
	}
}

type searchArgs struct {
	Q       string `json:"q" jsonschema:"advisory id (CVE-…, GHSA-…), configuration flag, project, version or text; 2–200 characters"`
	Project string `json:"project,omitempty" jsonschema:"project slug, e.g. cilium: only that project's releases; omit for every project"`
	Limit   int    `json:"limit,omitempty" jsonschema:"results per group, 1–200, default 20; totals counts each group before the cut"`
}

func (h *handlers) searchTool(ctx context.Context, req *mcp.CallToolRequest, args searchArgs) (*mcp.CallToolResult, any, error) {
	ctx = logging.RequestContext(ctx, "search", req)
	q := strings.TrimSpace(args.Q)
	if n := len([]rune(q)); n < 2 || n > 200 {
		return errResult(fmt.Errorf("q must be 2–200 characters")), nil, nil
	}
	limit, err := searchLimitArg(args.Limit)
	if err != nil {
		return errResult(err), nil, nil
	}
	// An unknown slug is an error, as in list_releases: no results for a name
	// spelled differently reads as "nothing matched".
	project := slugArg(args.Project)
	if project != "" {
		roster, err := h.api.Projects(ctx)
		if err != nil {
			return errResult(fmt.Errorf("could not read the project list: %w", err)), nil, nil
		}
		if !slices.ContainsFunc(roster, func(p upstream.Project) bool { return p.Slug == project }) {
			return errResult(unknownProject(project)), nil, nil
		}
	}
	raw, err := h.api.SearchRaw(ctx, upstream.SearchQuery{Q: q, Project: project, Limit: limit, Matches: true, Lang: answerLang})
	if err != nil {
		return errResult(err), nil, nil
	}
	if !isJSONObject(raw) {
		return rawResult(raw), nil, nil
	}
	b, err := searchAnswer(ctx, raw, project, limit)
	if err != nil {
		return errResult(fmt.Errorf("/v2/search: %w", err)), nil, nil
	}
	return rawResult(b), nil, nil
}

// searchAnswer passes a /v2/search answer on, checked against a server that
// ignored the arguments: rows of another project than project (when set) are
// dropped, each group is cut to limit, and matches_not_computed, first, counts
// the in_analysis releases matched through their analysis (matched kind other
// than release) that carry no matches. On an answer from a server that took the
// arguments none of this changes a row, and matches_not_computed is 0.
// Everything else is passed on as received, matches and matches_omitted
// included.
func searchAnswer(ctx context.Context, raw []byte, project string, limit int) ([]byte, error) {
	fields, err := readObject(raw)
	if err != nil {
		return nil, err
	}
	notComputed, dropped := 0, 0
	for i, fl := range fields {
		switch fl.Key {
		case "in_analysis", "in_release_notes", "in_linked_documents":
		default:
			continue
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(fl.Val, &rows); err != nil {
			return nil, fmt.Errorf("%s: %w", fl.Key, err)
		}
		kept := []json.RawMessage{}
		for _, r := range rows {
			var head struct {
				Project string `json:"project"`
				Matched *struct {
					Kind string `json:"kind"`
				} `json:"matched"`
				// nil when the row has no matches, or matches: null — both
				// "not listed", unlike matches: [].
				Matches *json.RawMessage `json:"matches"`
			}
			if err := json.Unmarshal(r, &head); err != nil {
				return nil, fmt.Errorf("%s: %w", fl.Key, err)
			}
			if project != "" && head.Project != project {
				dropped++
				continue
			}
			if len(kept) == limit {
				continue
			}
			kept = append(kept, r)
			if fl.Key == "in_analysis" && head.Matched != nil && head.Matched.Kind != "release" && head.Matches == nil {
				notComputed++
			}
		}
		fields[i].Val = writeArray(kept)
	}
	if dropped > 0 {
		// The server counted other projects' releases too: its totals would sit
		// next to rows of one project as if they were that project's, the very
		// answer /v2/search adds totals only on request to keep from 1.2.0.
		fields = slices.DeleteFunc(fields, func(f objField) bool { return f.Key == "totals" })
		// Rows were cut only because the server ignored project — an old server,
		// or a fault in a new one that the cut would otherwise hide. The count
		// is of the answer, never of the request (logging invariant).
		slog.WarnContext(ctx, "upstream search ignored the project filter", "upstream", "/v2/search", "rows_dropped", dropped)
	}
	nc, _ := json.Marshal(notComputed)
	return writeObject(append([]objField{{Key: "matches_not_computed", Val: nc}}, fields...)), nil
}
