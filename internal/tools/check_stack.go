package tools

// check_stack and check_upgrade: what an upgrade from the running version
// brings, as a briefing an agent can decide on.
//
// The privacy property check_stack exists for: what it sends upstream depends
// on project slugs only. For each component it asks for the project's release
// list and then for the project's newest releases (fetchSet) — the same
// requests whether the install runs the oldest version on record or the
// newest. Fetching only the releases above the running version would be
// cheaper, and it would tell the server the running version anyway: the first
// release fetched sits right above it. The range is then cut and compared in
// this process. check_upgrade is the other door and says so: it calls
// /v2/upgrade, which takes from/to as query parameters.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/basphere/ratatosk-mcp/internal/briefing"
	"github.com/basphere/ratatosk-mcp/internal/logging"
	"github.com/basphere/ratatosk-mcp/internal/release"
	"github.com/basphere/ratatosk-mcp/internal/releaseline"
)

// checkStackDef is check_stack as a client lists it. The description stays
// under 4,096 characters: Claude Code cuts a tool description there when tools
// load at startup, and 1.2.0's 6,052 characters (7,667 before this rewrite)
// put the input rules, could_not_check, tracked:false and the data sentence
// after the cut (plan.md 3.3 in the ratatosk app repository,
// docs/eval/mcp-field-review-2026-11-29/; a test holds the length). What a call
// needs comes first; how to read an answer is pointed to read_first and hint,
// which the answer carries, and changes_more's line fields and server_version
// are left to docs/tools.* (decision of 2026-11-29). check_upgrade keeps its
// own description, opened by routeDescribe.
func checkStackDef() *mcp.Tool {
	return &mcp.Tool{
		Name:        "check_stack",
		Annotations: &mcp.ToolAnnotations{Title: "Check a running stack", ReadOnlyHint: true},
		Description: "Without detail, the first answer is a route (answer_kind \"route\"): one step per minor version per " +
			"component, listing all security, breaking, and deprecation changes by title only. One-step components " +
			"return briefings (answer_kind \"briefing\"); unchecked go in could_not_check; if no component has 2+ " +
			"steps, the answer is a briefing (answer_kind top-level only). detail:\"brief\": full-range briefing; " +
			"detail:\"full\": releases verbatim. Checks running versions, returning newer releases to target_version, " +
			"oldest first. Compares INSIDE THIS SERVER PROCESS via recent releases per slug (same requests for any " +
			"running version), so running versions are never sent upstream. Run the server yourself and they never " +
			"leave your infrastructure; on the hosted endpoint they transit server memory only and are not logged. " +
			"target_version defaults to newest on the running release line, which is a tag prefix such as flagd/ or " +
			"lts-, not a minor version (v1.36.5 to v1.37.x). same_minor:true stops at newest patch of running minor, " +
			"per component or top-level (for all without same_minor:false or target_version above running). Answers " +
			"have no size cap. Narrow via top-level kinds (keeps only named kinds), same_minor, fewer components, or " +
			"target_version. A repo can publish separate products/channels (containerd api/, Flatcar lts vs stable, " +
			"openfeature flagd vs core), with NO cross-line order; compares the running line only, so pass tags with " +
			"their prefix as published (\"flagd/v0.16.1\", \"lts-4081.3.9\"). Build suffixes " +
			"(v1.37.6-1789133542-<commit>) are stripped on read (version_read_as). Pass version_source per component " +
			"(e.g. daemonset image tag, user stated); echoed for audit. Cannot inspect environment to verify " +
			"versions; older than all recorded releases is flagged in note. could_not_check: unchecked components " +
			"(unknown project, unparseable version, no releases on the line, or running version newer than every " +
			"release analyzed on the line: unanalyzed or misread); tracked:false = unknown slug: check list_projects " +
			"(case/outer spaces ignored); unlisted is NOT covered (no coverage, not safety). " +
			DataNote + " " +
			"Routes fold adjacent steps without must_read (never across major), give step counts/advisories, and " +
			"title important_fixes if in kinds. Briefings: before_upgrade has all releases' items with body/folded " +
			"(recurring text once at newest, rest in also_in). changes: up to 20 security (severest first), 20 " +
			"breaking, 10 deprecations, 10 important_fixes with bodies (action items first per kind); also affects, " +
			"actions, no_downgrade, removed_in. enhancements, dependency_updates, other in summary only. " +
			"action_required (breaking)/also_required (security): actions required by release notes; no_downgrade: " +
			"upgrade cannot be rolled back; removed_in: version when removal occurs; security_unclear: two checks " +
			"disagree on whether this change is a security fix, and sources do not resolve it, so it keeps the first " +
			"kind; severity: grade in this project's own advisory. " +
			ownerNote + " " +
			"changes_more: overflow security, breaking, and deprecation changes, one per line. Multi-line fixes count " +
			"once per release; counts/warnings include excluded_on_branch (advisories once, severest first); " +
			"warnings.critical minus warnings.critical_excluded_on_branch (summary/release) = newly fixed criticals. " +
			"gaps: skipped versions (intervening may be unanalyzed). later_for_running: post-release events on " +
			"running version (earlier defects stay on origin version; an empty list does not mean no defect); " +
			"later_in_range: problems only (regression_fixed, known_issue_fixed). Later same-branch re-cited " +
			"advisories are listed separately (follow-up). read_first: routes (must_read, lines, next, verify); hint: " +
			"briefings; get_release(project, version, changes:[id, …]) reads bodies/evidence.",
		InputSchema: checkStackSchema(),
	}
}

type componentReport struct {
	Project        string `json:"project"`
	RunningVersion string `json:"running_version"`
	// VersionReadAs (1.2.0) is the version checked when it is not the one
	// passed: an image build suffix was dropped.
	VersionReadAs string `json:"version_read_as,omitempty"`
	VersionSource string `json:"version_source,omitempty"`
	TargetVersion string `json:"target_version,omitempty"`
	Tracked       *bool  `json:"tracked,omitempty"`
	Note          string `json:"note,omitempty"`
	briefing.Briefing
	Gaps            []releaseline.Gap `json:"gaps,omitempty"`
	NotRead         []string          `json:"releases_not_read,omitempty"`
	LaterForRunning []json.RawMessage `json:"later_for_running,omitempty"`
	Full            []json.RawMessage `json:"releases_full,omitempty"` // detail:"full" only
	FullOmitted     int               `json:"releases_full_omitted,omitempty"`
	// The documents the briefing was built from, and every one the call read
	// for the component: a route reads its steps' advisories and the
	// project's release notes page from them (stackAnswer).
	rangeDocs []*release.Doc
	allDocs   map[string]*release.Doc
}

// untrackedReason answers a component whose project is neither a slug nor an
// image alias. It leads with checking the slug, because a name in another form
// is the likelier cause; the warning that matters if it really is untracked
// stays: no coverage is not safety.
const untrackedReason = "unknown project name — not a slug ratatosk knows: check the slug with list_projects " +
	"(the project may be listed under another slug); if it is not listed, ratatosk does NOT track it, so no " +
	"changes here means no coverage, not safety"

type uncheckable struct {
	Project string `json:"project"`
	Version string `json:"version"`
	Reason  string `json:"reason"`
}

func (h *handlers) checkStackTool(ctx context.Context, req *mcp.CallToolRequest, args checkStackArgs) (*mcp.CallToolResult, any, error) {
	ctx = logging.RequestContext(ctx, "check_stack", req)
	if len(args.Components) == 0 {
		return errResult(fmt.Errorf("components is required — %s", componentsShapeHint)), nil, nil
	}
	if len(args.Components) > maxComponents {
		return errResult(fmt.Errorf("too many components: %d (max %d)", len(args.Components), maxComponents)), nil, nil
	}
	// A component without a project is refused, never scanned. Upstream reads a
	// missing project filter as "every project", so one such component used to
	// page the whole corpus: a model that sent project_slug got 2,435 changes
	// back in a 676,771-character answer and timed out re-reading it (hub,
	// 2026-09-28).
	for i, comp := range args.Components {
		if strings.TrimSpace(comp.Project) != "" {
			continue
		}
		sent := comp.sentKeys
		if sent == "" {
			sent = "none"
		}
		return errResult(fmt.Errorf("component %d has no project (keys received: %s) — %s", i+1, sent, componentsShapeHint)), nil, nil
	}
	full, err := detailArg(args.Detail)
	if err != nil {
		return errResult(err), nil, nil
	}
	kindSet, err := kindsArg(args.Kinds, !full)
	if err != nil {
		return errResult(err), nil, nil
	}
	// Two range ends at once: whichever one won, the caller would read the
	// range as the other one's.
	for i, comp := range args.Components {
		if comp.SameMinor && strings.TrimSpace(comp.TargetVersion) != "" {
			return errResult(fmt.Errorf("component %d (%s) sets both same_minor and target_version — pass one: target_version for a given destination, same_minor for the newest patch of the running minor", i+1, truncate(comp.Project, 80))), nil, nil
		}
	}
	// same_minor at the top of the call (1.3.0) is the default of every
	// component. What a component says for itself wins — same_minor:false, or
	// a target_version — and its note says so; whether a target_version can be
	// used is known only once the component's releases are read, so that case
	// is settled there (stackRun.check).
	if args.SameMinor {
		for i := range args.Components {
			switch comp := &args.Components[i]; {
			case comp.sameMinorSaid && !comp.SameMinor:
				comp.callSameMinor = callSameMinorOff
			case strings.TrimSpace(comp.TargetVersion) != "":
				comp.callSameMinor = callSameMinorOrTarget
			default:
				comp.SameMinor = true
			}
		}
	}

	roster, err := h.api.Projects(ctx)
	if err != nil {
		return errResult(fmt.Errorf("could not read the project list: %w", err)), nil, nil
	}
	slugs := map[string]bool{}
	aliasOf := map[string]string{}
	for _, p := range roster {
		slugs[p.Slug] = true
		for _, a := range p.ImageAliases {
			aliasOf[strings.ToLower(a)] = p.Slug
		}
	}

	// The same component listed twice gets one report. Each copy used to be
	// checked and answered again: a hundred copies of one project made one call
	// carry forty identical reports (independent review, 2026-11-11).
	times := map[stackComponent]int{}
	comps := make([]stackComponent, 0, len(args.Components))
	for _, comp := range args.Components {
		comp.Project = slugArg(comp.Project)
		comp.sentKeys = ""
		comp.sameMinorSaid = false // read above; "same_minor": false and no same_minor are one component
		if times[comp]++; times[comp] == 1 {
			comps = append(comps, comp)
		}
	}

	run := &stackRun{h: h, slugs: slugs, aliasOf: aliasOf, times: times, full: full, kinds: kindSet,
		reports: make([]componentReport, 0, len(comps))}
	for _, comp := range comps {
		if err := run.check(ctx, comp); err != nil {
			return errResult(err), nil, nil
		}
	}

	out := map[string]any{
		"components":     run.reports,
		"privacy":        "versions were compared in this process; upstream requests named project slugs only (each project's recent releases, the same whatever version runs)",
		"server_version": h.version,
	}
	if len(run.cannot) > 0 {
		out["could_not_check"] = run.cannot
	}
	if full {
		res, err := jsonResult(out)
		return res, nil, err
	}
	return h.stackAnswer(out, run, args) // it adds hint
}
