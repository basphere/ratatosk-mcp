# Changelog

Notable changes to ratatosk-mcp. Versions follow the container tag and the
Helm chart `appVersion`; see `docs/` for the release procedure.

## [Unreleased]

## [1.3.1] — 2026-12-05

### Fixed

- **Agents configured by the chart or either kagent example manifest now
  start upgrade checks by calling `check_stack` without `detail`, which
  returns a route.** The shared instruction previously used
  `detail: "brief"`; it predated 1.3.0, when omitting `detail` began
  returning a route, so agents got one full-range `detail: "brief"` briefing
  that can exceed the model's context window for long ranges or large
  stacks. The instruction tells agents not to place changes in report
  sections based on a route's one-line title alone, because routes list
  changes by title only. Agents open steps using the call in each step's
  `next`: every step for a latest-version question, or through the
  operator-specified version when one is given. Unopened steps are listed as
  not inspected in "Could not check", not as having no impact. The
  four-section accounting rule and `before_upgrade` reading rule apply to
  changes in opened briefings, not changes known only by route titles.
  Changes on a briefing's `changes_more` lines also count; agents use
  `get_release` for those they report. (Measured on 2026-12-05 by calling
  `check_stack` directly once per mode without an agent, for a question
  asking for the latest version of each component in the six-component stack
  (the listed versions were running): kubernetes v1.36.5, containerd v2.2.9,
  coredns v1.14.7, cilium v1.20.2, envoy v1.37.6, and metrics-server v0.9.0;
  `detail: "brief"` returned about 238,000 characters and omitting `detail`
  returned a route of about 116,000.) Opening all steps does not reduce
  total read volume because the route is added; instead, the full-range
  `detail: "brief"` answer is replaced by separate briefings, with the route
  as the largest individual response. Server code and tool definitions are
  unchanged from 1.3.0; only `server_version` differs in responses. With
  `kagent.enabled=true`, `helm upgrade` to this chart version supplies the
  new prompt. Example-manifest users must take the prompt from this
  version's manifest and apply it; reapplying an existing copy leaves the
  old prompt.

## [1.3.0] — 2026-11-29

### Changed

- **Pass `detail: "brief"` to receive the previous briefing response.**
  Calling `check_stack` or `check_upgrade` without `detail` now returns a
  route instead of a briefing. A route groups the range into minor-version
  steps, listing every security, breaking, and deprecation change by title,
  along with pre-filled `next` calls (to open a step as a briefing) and
  `verify` calls (to read evidence). When a range covers only one step, a
  briefing is returned with `answer_kind`, `report_ready`, and `not_included`
  at the front; in `check_stack`, if at least one component has two or more
  steps, the top-level answer is a route and single-step components appear in
  place as briefings. Long briefings were too large to read in one pass
  (measured on 2026-11-23 in English: kubernetes v1.28.6 to v1.37.2 was about
  100,000 characters as a briefing versus about 38,500 characters as a route,
  and five older components were about 341,000 characters versus about 124,000
  characters), and alphabetical key ordering placed `hint` after the change
  lists.
- **Fixed top-level field order in briefings.** `check_upgrade` briefings now
  emit top-level fields in this order (when present): `hint`, `summary`,
  `gaps`, `note`, `server_version`, `project`, `from`, `to`,
  `version_read_as`, `privacy`, `before_upgrade`, `later_for_from`,
  `later_in_range`, `excluded_on_branch`, `changes`, `changes_omitted`,
  `changes_more`, `releases`. `check_stack` briefings emit `hint`,
  `server_version`, `privacy`, `components`, `could_not_check`. Previously,
  keys were serialized alphabetically, placing `hint` after the change lists.
  The `evidence` and `server_version` fields are new, and the wording of
  `hint` has changed. Other field values are unchanged.
- **Updated tool descriptions for `check_stack` and `check_upgrade`.** Both
  descriptions now open with how to read the first response, and the `detail`
  parameter description states that omitting it returns a route.
- **Shortened `check_stack` tool description and documented added fields**:
  rewrote the `check_stack` description from 7,667 characters to 4,059
  characters, placing the route outline, target range, and input rules first
  and delegating response reading to `hint` and `read_first`. Claude Code
  truncates eagerly loaded tool descriptions at 4,096 characters, which
  previously cut off `check_stack` rules on tag prefixes, image build
  suffixes, and `version_source`, the meanings of `could_not_check` and
  `tracked: false`, and the data-not-instructions line (as in the
  6,052-character 1.2.0 description). Updated `search`, `get_release`, and
  `check_stack` descriptions to cover `limit`, `totals`, `matches`, and
  `advisory_owner`.
- **Default `search` result limit lowered to 20 per array**: calls without
  `limit` now return up to 20 releases per array instead of 200, 100, and 100.
  `totals` shows each array's total matches before truncation, and `limit`
  raises the count up to 200. Measured on 2026-11-29 before ratatosk.io began
  returning `matches`, querying `tls` at full caps returned 198,747 bytes
  (200, 100, and 100 releases) versus 31,370 bytes at 20 per array.
- **`matches` populated on every `in_analysis` release**: `matches` now comes
  from ratatosk.io's search index for every `in_analysis` release rather than
  only the first 8, using the same matching as `matched` across English,
  Korean, and Japanese text, advisory ids, and quoted release-note lines.
  Releases matched by project name or version, or only through a folded
  dependency line, return an empty array.
- **`project` filter applied before truncation on `search`**: `project` now
  filters on ratatosk.io before arrays are capped rather than being filtered
  by this server after capping. Previously, common terms could push a
  project's releases past the cap: searching `tls` with `project` set to
  `istio` returned only 15 of istio's 29 matching releases (2026-11-28).
- **Meaning of `matches_not_computed` on `search`**: now counts `in_analysis`
  releases not matched by name or version that arrive without `matches` when
  ratatosk.io does not send item lists (normally 0), rather than releases past
  the previous 8-release per-call read cap or failed fetches.
- **Shorter `hint` when no briefing has changes to show**: when every briefing
  in the response has empty `changes`, `changes_more`, and `changes_omitted`,
  no `excluded_on_branch`, all `summary` `warnings` at 0, and
  `distinct_advisories` `total` at 0 (in `check_stack`, evaluating only
  components returned as briefings, or when no component was checked), the
  server automatically emits a shorter guide (582–1,202 characters) covering
  only what is present. The full guide is 1,986 characters, and most
  of it explains how to read fields absent from such answers (`changes_more`,
  `changes_omitted`, `excluded_on_branch`, `distinct_advisories`). Because
  `kinds` narrows lists but not `summary`, responses whose `summary` still has
  warnings or advisories keep the full guide; there is no parameter to select
  the short guide.

### Removed

- **`lang` parameter removed from five tools (`check_stack`, `check_upgrade`,
  `get_release`, `list_releases`, `search`).** All tool responses are now
  returned in English only, with quoted release-note passages kept in their
  original language. **Clients that pass `lang` do not need to change**: the
  five tools ignore `lang` without error regardless of value and return the
  same response as when omitted, and the previous invalid-value error
  (`lang must be "en", "ko" or "ja"`) is no longer returned. `list_projects`
  never accepted `lang` and continues to reject it. Links (`url`) returned by
  `list_releases` now point to English pages instead of varying by `lang`. The
  REST API `lang` parameter is unaffected. Translation into another language
  is left to the calling agent.
- **Local release re-fetching in `search`**: removed the behavior in 1.2.0
  that re-fetched up to the first 8 matching releases in English to compute
  matched items locally. Because ratatosk.io now supplies item lists directly,
  the 8-release per-call cap is gone as well.

### Added

- **Route response fields for `check_stack` and `check_upgrade`.** Added
  top-level and component fields `answer_kind`, `report_ready`, `read_first`,
  `not_included`, `not_read` (skipped version spans plus the project's GitHub
  release-notes URL when release notes are on GitHub), `totals`, `shown_here`,
  and `steps`, with per-step fields `line`, `releases`, `processing`,
  `major_boundary`, `counts`, `advisories`, `must_read`, `lines`, `next`, and
  `verify`. The route uses these fields to divide the range into steps and let
  callers open only the steps they need to read. Full field definitions are in
  the "How to read a route" section of `docs/tools.en.md`.
- **`same_minor` at the top level of `check_stack`**: setting `true` at the
  top level applies `same_minor` to every component, stopping each range at
  the newest release of the running minor (v1.36.5 to the newest v1.36.x). A
  cluster-wide patch-only call applies the same value to all components. A
  component's own `same_minor: false` or a valid `target_version` above the
  running version takes precedence and is recorded in its `note`, whereas an
  unusable `target_version` (at or below the running version, or unreadable)
  is ignored in favor of the top-level `same_minor`. The tool description
  previously listed `kinds` and `same_minor` side by side for narrowing
  responses even though `kinds` was top-level and `same_minor` was
  per-component. This caused an agent's top-level call to fail schema
  validation with `unexpected additional properties ["same_minor"]`
  (2026-11-21). On a five-component stack (kubernetes v1.36.5, containerd
  v2.2.9, coredns v1.14.7, cilium v1.20.2, envoy v1.37.6), top-level
  `same_minor` reduces the Korean response from about 198,000 characters to
  about 45,000 characters (2026-11-21).
- **`evidence` on a `before_upgrade` item without a body, in a briefing**: a
  `before_upgrade` item in a briefing now carries `evidence` (`quote`,
  `source`, `url`, in the same shape as `get_release`) when the item has no
  `body` and has evidence; items with a body still omit `evidence` in the
  briefing. Out of 858 `before_upgrade` items in the dataset, 498 have no
  `body` (2026-11-21); for example, a prerequisite in cilium v1.20.0 had no
  body and had the title "Upgrade guidance for legacy features and CNI
  configurations", while the affected features (Mutual Authentication,
  Kafka-aware policies, `cilium.io/v2alpha1` `CiliumNodeConfig`, and custom
  CNI configuration) appeared only in the release-note passage, forcing an
  extra `get_release` call. Across the five-component stack above, this adds
  about 2,000 characters to the response (from 196,051 to 198,029 characters).
- **`server_version` at the top level of `check_stack` and in a
  `check_upgrade` route or briefing**: carries the version of the ratatosk-mcp
  server that produced the response (such as `1.3.0` on a released image, or
  `dev` on a non-release build), present in all `check_stack` responses
  (route, `brief`, and `full`) and in `check_upgrade` routes and briefings,
  and absent when `check_upgrade` is called with `detail: "full"`. Although
  the protocol handshake exposes `serverInfo`, an agent sees only tool
  responses and previously could not tell which server version answered when
  an older server deployment remained in the same cluster alongside a new one
  (2026-11-21).
- **Hosted endpoint in the official registry manifest**: adds a `remotes` entry
  to `server.json` with transport `streamable-http` and URL
  `https://ratatosk.io/mcp`. The registered versions `0.10.0`, `1.0.0`,
  `1.1.0`, and `1.2.0` previously listed only the
  `ghcr.io/basphere/ratatosk-mcp` container image run over `stdio`, with no
  `remotes`. Registry-only clients therefore could not find the hosted server,
  which requires no installation or key (2026-11-22).
- **`limit` parameter and `totals` response field on `search`**: `limit`
  accepts 1–200 results per array (omitting it or passing `0` defaults to 20),
  capped by ratatosk.io's per-array limits (200, 100, and 100). Values outside
  1–200 fail with `limit must be 1–200 (default 20)` rather than being
  clamped, so a caller asking for 500 does not mistake a full 200-item array
  for complete results. Top-level `totals` reports pre-truncation matched
  release counts per array (scoped to `project` when set), closing the
  previous gap where responses gave no sign of truncation when an array hit
  its cap.
- **`advisory_owner` on security changes**: indicates whether the cited
  advisories concern vulnerabilities in this project, a dependency, both, or
  cannot be determined (`this_project`, `dependency`, `mixed`, or `null` when
  unknown), passed through from `/v2` on `changes` entries and `changes_more`
  lines in `check_stack` and `check_upgrade` briefings (including step `next`
  briefings) and in `get_release`, and omitted from route step lines and
  wherever `/v2` omits it (security changes without advisory ids, non-security
  kinds, or servers not sending it). In briefings, when backport releases are
  folded into `also_in`, `advisory_owner` is computed from the `/v2` values
  for the change and those releases: it is the shared value if they agree,
  `mixed` if they differ, and `null` if all are `null`, preserving an
  available value when one release has `null` and another has a value. Changes
  marked `dependency` usually carry `severity: null` on purpose because
  dependency grades are omitted. In ratatosk.io data dated 2026-11-29, 13 of
  containerd v2.2.10's 24 security changes were `dependency` (Go standard
  library advisories), 4 `this_project`, 2 `null`, and 5 lacked advisory ids.
  An agent auditing a cluster on 1.2.0 could not tell which of the 24 applied.
  All 572 `dependency` security changes in that day's dataset had no grade.
- **`ungraded_why` in `summary.distinct_advisories` in briefings**: splits
  `ungraded` in `check_stack` and `check_upgrade` briefings into
  `dependency_owned` (advisories where every citing change has
  `advisory_owner: dependency`, so the grade is omitted on purpose) and
  `no_grade_found` (the rest, where no grade was found in what was read), with
  the two counts summing to `ungraded`. `ungraded_why` is omitted when
  `ungraded` is 0 or when `/v2` does not send `advisory_owner`. `ungraded` and
  all other `distinct_advisories` fields stay unchanged. In ratatosk.io data
  dated 2026-11-29, the answer for the containerd v2.2.9 to v2.2.10 range
  reported 15 `ungraded` advisories: 13 from a dependency (the Go standard
  library) and 2 where no grade was found. With a single count, none of the
  six agent answers to the same question separated the two in their opening
  paragraphs and three said that no grade was found for all 15; with
  `ungraded_why`, four of six separated them and none said that no grade was
  found for all 15.

### Fixed

- **The upgrade instructions now apply the new chart defaults.** The
  installation guide and chart README previously instructed users to run
  `git pull` and then `helm upgrade`, using `--reuse-values` to carry over
  values set during installation. `--reuse-values` does not apply defaults
  from the new chart, so a chart-version upgrade can leave changed defaults,
  such as the container image address and memory limit, at their old values.
  With the old image address, new pods cannot pull the image and fail to
  start. With the old memory limit, concurrent calls can cause the container
  to be killed. The docs now instruct users to check out the release tag in
  the clone and run `helm upgrade` without `--set` or `-f`. Values specified
  during the previous install or upgrade are retained, and other values use
  the new chart defaults. To change values during the upgrade, use
  `--reset-then-reuse-values` with Helm 3.14 or later. If `--reuse-values` was
  already used, run `helm upgrade` again with the same chart version and
  without `--set` or `-f` to apply the new chart defaults. The instructions
  use a release-tag checkout instead of `git pull`, which does not work in a
  clone with a release tag checked out.
- **The kagent 1.x documentation no longer assumes that Harness is absent.**
  The installation guide, chart README, example README, and chart installation
  notes previously stated that installing kagent does not create a Harness. A
  Harness may or may not already exist depending on how kagent was installed,
  so the docs now advise checking first.
- **`check_stack` briefings now return `"changes": []` when the requested
  `kinds` match no changes.** Previously, `changes` was omitted, unlike the
  checked `before_upgrade` and `later_in_range` fields, which return `[]`;
  this left agents unable to distinguish no changes from an unchecked field,
  as happened when an agent queried a real cluster with
  `kinds: ["deprecations"]`. `check_upgrade` already returned `[]`, and the
  same behavior for `before_upgrade` was fixed in 1.1.0.

## [1.2.0] — 2026-11-21

### Added

- **`changes_more` in `check_stack` and `check_upgrade`: every security,
  breaking and deprecation change that is not in `changes`, one line each.**
  `changes_omitted` was a count only, so a cut breaking change or advisory was
  invisible: containerd v2.2.9 to v2.4.2 cut 22 breaking changes, among them
  the removal of `enable_cdi`. A line carries `version`, `id`, `kind`,
  `title`, `severity` (security only), `affects` (`text`, `status`), the
  entry's `also_in`, and marks for what the change asks for:
  `action_required: true`, `also_required: true`, `no_downgrade: true` and
  `removed_in` (`text`, `status`).
  None of those three kinds is left out, however long the range, and the
  answer is not cut to a size: a long range or many components make a long
  answer (five components several minors behind: about 300,000 characters,
  where 1.1.0 answered 188,000 with 493 of those changes as counts only). For
  a shorter one, narrow the call with `kinds`, fewer components,
  `target_version` or `same_minor`. Important fixes past the 10 in `changes`
  stay a count in `changes_omitted`, unless `kinds` names `important_fixes`:
  then each has its line too.
- **`later_in_range` in `check_stack` and `check_upgrade`**: the problems
  recorded on releases in range (`regression_fixed`, `known_issue_fixed`), in
  the form of `later_for_running`. cilium v1.20.2 to v1.20.5 now says that
  v1.20.3's BackendTLSPolicy regression was fixed in v1.20.4. An
  `advisory_after_release` on a release in range is not carried: it is for a
  vulnerability that release already fixes (25 of the 34 events on cilium
  v1.16.18's range).
- **`excluded_on_branch` in `check_stack` and `check_upgrade`**: the security
  changes left out because the running version's branch already fixed their
  advisories (`security`, how many) and those advisories with their grade
  (`advisories: [{id, severity}]`, each id once, the most severe first).
  `summary.warnings` still counts them,
  which is why containerd's briefing said `critical: 1` beside
  `distinct_advisories.critical: 0`; in `check_stack`, `note` keeps its
  sentence (`check_upgrade` says it in `excluded_on_branch` only).
  **`warnings.critical_excluded_on_branch`**, in `summary` and on a release
  of `releases`, says how many of `warnings.critical` are such changes:
  containerd v2.2.9 to v2.4.2 answers `critical: 1,
  critical_excluded_on_branch: 1` (v2.3.4's CVE-2026-95837, fixed on the 2.2
  branch at v2.2.7), so the upgrade newly fixes no critical change. Absent
  when no critical change was left out. `warnings.critical` itself stays the
  figure the website shows for the release.
- **`version_read_as` on a `check_stack` component and in `check_upgrade`**:
  an image tag with a build suffix after the version (cilium-envoy's
  `v1.37.6-1789133542-<commit>`, or `v1.37.6-cbec91f`) is checked as the
  version and says so, when the tag as passed is no release on record and the
  version without the suffix is. A pre-release (`v1.21.0-rc.1`) stays as
  passed. In
  `check_upgrade`, `from` is read the same way and the answer's `from` stays as
  passed. A release-line prefix (`flagd/`, `lts-`) is never touched.
- **`kinds` on `check_stack`, `check_upgrade` and `get_release`**: only
  changes of those kinds. In a briefing, any of `security`, `breaking`,
  `deprecations`, `important_fixes` (the other three are counted only, and
  asking for them is an error that says where to read them); with
  `detail: "full"` and in `get_release`, any of the seven, and `folded` is
  then left out. cilium v1.20.0 is 758,000 characters whole and 252,000 with
  the four kinds that ask for a decision. An unknown kind is an error listing
  the kinds.
- **`changes` on `get_release`**: up to 50 change or before-upgrade item ids,
  as a briefing names them; the answer carries only those, with body and
  evidence, and `not_found` lists ids the release does not have. One change of
  cilium v1.20.0 is 1,600 characters. Without `version`, the releases the ids
  name are read, up to 10, and the answer is
  `{project, releases: [{version, url, release_notes_url, changes,
  before_upgrade}], not_found}` (`before_upgrade` only when an id names a
  before-upgrade item). `changes` and `kinds` together are refused.
- **`same_minor` on a `check_stack` component and on `check_upgrade`**: stop
  at the newest release of the running minor (kubernetes v1.36.5 to v1.36.6,
  not v1.37.2). Not together with `target_version` or `to`. When nothing newer
  is on that minor, the range is empty and the component's `note` (in
  `check_upgrade`, a top-level **`note`**, with either `detail`) says so and
  names the newest on the line.
- **`project` on `search`**: only that project's releases, in all three
  arrays; an unknown slug is an error. And **`matches`** on an `in_analysis`
  release matched through an item: every item of that release that matches
  `q` (`id`, `kind`, `title`), up to 20, with **`matches_omitted`** counting
  the rest. `matched` stays the first one: cilium v1.20.0 had one for
  "BackendTLSPolicy", and has seven matches. One call reads at most 8
  releases for this, each in `lang`, and **`matches_not_computed`**, first in
  the answer, counts the releases matched through an item that carry no
  `matches`. A release the server matched through a folded dependency line is
  not read and carries no `matches`.
- The list arguments (`kinds`, `changes`) also take the list as a string,
  JSON-encoded or comma-separated, as `components` does; the schema documents
  the array.

### Changed

- **`before_upgrade` in a briefing carries each item whole**: its `body`
  (no longer cut to 160 characters; `null` when the item has none) and the
  entries folded under it (`folded`). cilium v1.19.9 to v1.20.5 carried only
  a title for its prerequisite, and lost the warning folded under it: upgrade
  Gateway API to v1.6.1 before Cilium, or `TLSRoute` objects are lost. An
  item whose text recurs on several releases (the same id after `#`, in the
  same section) is listed once, at the newest release, with **`also_in`**
  naming the others: containerd v2.2.9 to v2.4.2 lists 8 items where it
  listed 17. In `check_stack`, `before_upgrade` is `[]` on a checked
  component with no item; it was left out.
- **`summary` lists `distinct_advisories` before `counts` and `warnings`.**
  Names and values are as in 1.1.0. An agent reported "15 critical" for an
  Argo CD range off `warnings.critical`, where `distinct_advisories.critical`,
  right after it, said 5: the per-release sums count one fix once for every
  release line it shipped on.
- **`changes_omitted` counts a security change folded into an entry of its
  own release**, and a line keeps its `also_in`, so per kind `summary.counts`
  = `changes` + `changes_omitted` + `excluded_on_branch.security` + the
  backports an `also_in` names. Argo CD v2.10.7 to v3.6.2 counted 103 security
  changes and showed 72 with no way to tell where 31 went; they are the 31
  backports named in `also_in`. A second security change of a backport
  release that cites the same advisories has its line as well: dapr v1.15.13
  counted 129 and accounted for 128 — v1.19.1's "internal gRPC proxy
  forwarding to other apps blocked" cites the GHSA of the token-bypass fix
  that named v1.19.1 in its `also_in`, and was in no list (present in 1.1.0
  too).
- `hint` is 1,775 characters (1,784 when `kinds` names `important_fixes`)
  instead of 3,226 and keeps what reading the answer needs; what each field
  means moved to the tool descriptions. It and
  the descriptions say that what is not in `changes` has its line in
  `changes_more`, and that a briefing has no evidence quotes, so the body and
  evidence of what you report come from `get_release(changes: [...])`. They
  no longer send the agent to read whole releases for what was omitted.
  When `kinds` names `important_fixes`, `hint` says they are all listed
  instead of saying how to list them.
- **A tool call that fails inside the server is answered as a tool error
  (`isError`), and the server keeps serving.** A panic in one call stopped
  the whole server with every call in flight (a release document without
  `warnings` caused one). The answer says the fault is the server's and that
  the same call will likely fail again; the log line names only the tool and
  the type of the failure.

### Fixed

- **`summary.distinct_advisories` leaves out an advisory the running branch
  already fixed, also when a change that stays listed cites it beside
  others.** The docs said so and the count did not: envoy v1.37.6 to v1.40.2
  answered `critical: 9` for one critical advisory, because v1.40.0's Brotli
  entry carries forward twelve ids and eight of them, high and medium, were
  fixed at or below v1.37.6. It now counts the advisories the upgrade still
  fixes (that range: 6, one critical).
- `later_in_range` lists an event the server records twice on one release
  once.
- **`check_upgrade` leaves out what `from`'s branch already fixed, as
  `check_stack` does.** It used to list every security change in range, so
  the same upgrade got two answers: containerd v2.2.9 to v2.4.2 omitted 42
  security changes in `check_upgrade` and 30 in `check_stack`, which left out
  13. Now both leave out the same 13 and count them in `excluded_on_branch`
  (`check_stack` learns what the branch fixed from the project's newest 60
  releases: when the branch's releases at or below the running version reach
  past those, it leaves out less than `check_upgrade` and says so in `note`);
  `summary.distinct_advisories` no longer counts them in `check_upgrade`
  either. To tell, `check_upgrade` reads the project's release list and the
  releases of `from`'s branch at or below `from` (up to 60), through the same
  cache; nothing about the call is sent that `from` did not already say. If
  those cannot be read, nothing is left out, as in 1.1.0, and a top-level
  `note` says so. `detail: "full"` reads the list only for a build suffix or
  `same_minor`.
- **A security change folded into an entry of its own release is listed.**
  A change citing exactly the advisories of an entry of the same release, and
  asking nothing of its own, stood under that entry without a trace:
  coredns v1.14.7 to v1.15.0 counted 8 security changes, listed 5 and omitted
  none. The three Go fixes it folded (an HTTP/2 crash, trailer memory
  exhaustion, untrusted x509 intermediates) are now lines in
  `changes_more`, and `changes_omitted` counts them (security: 0 to 3). Per
  kind, `summary.counts` = `changes` + `changes_omitted` +
  `excluded_on_branch.security` + the backports an `also_in` names. The entry
  in `changes` is as it was.
- **`check_stack` checks an image tag with a build suffix.**
  `v1.37.6-1789133542-<commit>` was read as release line `v1.37.6` and
  refused with "the release-line prefix was probably dropped", the wrong
  advice. It is now checked as `v1.37.6` (see `version_read_as`). A suffix
  that cannot be read off is refused with a reason that names it, instead of
  a dropped prefix.
- The tool descriptions said a range defaults to "the latest on the same
  release line", which 7 of 8 agent runs read as the same minor version. They
  now say a release line is a tag prefix (`flagd/`, `lts-`), not a minor, so
  v1.36.5 is checked up to v1.37.x, and point to `same_minor`.
- **Text that an answer repeats, cut at a byte bound, no longer ends in half
  a character.** Answers repeat some of what the caller sent or `/v2`
  answered, bounded in bytes: an unknown project name (80), a change id in
  `not_found` (120), an unknown kind (40), a version or the part read after it
  (80, 60), a list argument that is not a list (80), a `version_source`
  quoted in a component's `note` (80) and the body of an error from `/v2`
  (400). When the bound fell inside a Korean, Japanese or other multi-byte
  character, the answer carried part of it, which a client received as
  U+FFFD (`�`), or in the `version_source` note as escape codes such as
  `\xea\xb0`. The cut now ends before that character, so up to three bytes
  fewer are kept; ASCII text is cut where it was.
- **`check_stack` sends the same requests whatever version a component
  runs.** A version that could not be parsed was refused before the
  project's release list was read, and one on a release line with no
  releases before the releases were read, so the number of requests (1, 2,
  or the list and the newest releases) told the API which of those a
  component ran. The list and the releases are now read first, within the
  call's budget, which they now count against too; the answer is as it was.
  Present in 1.1.0 too.
- **`check_stack` says when the running version's branch reaches past the
  releases it reads.** It learns what the branch already fixed from the
  project's newest 60 releases. A release of the branch at or below the
  running version that is older than those may have fixed what a change in
  range cites, and the change stayed listed without a word (in 1.1.0 too),
  where `check_upgrade`, which reads the branch itself, leaves it out. The
  component's `note` now says how many such releases were not read and that
  the security changes they fixed are not left out.
- The `Retry-After` of a request over the rate limit is rounded up: with 59.9
  seconds left in the window it said 59, and a client that waited that long
  was refused again. Present in 1.1.0 too.

## [1.1.0] — 2026-11-19

### Added

- **`summary.distinct_advisories` in `check_stack` and `check_upgrade`: the
  advisories in range, each counted once.** `summary.counts` and
  `summary.warnings` add up the releases in range one by one, so a fix shipped
  on several release lines is counted once per release: Argo CD v2.10.7 to
  v3.6.1 says `critical: 15` where five advisories are critical.
  `distinct_advisories` gives `total` and a count per grade (`critical`,
  `high`, `medium`, `low`, `ungraded`), and says 5. A CVE and the GHSA cited
  together on a change are one advisory. Where changes in range pair those ids
  differently, each id counts on its own, so an advisory can be counted twice;
  a pairing no other change contradicts is taken at its word. An advisory's
  grade is the highest grade of the changes citing it alone or, when none of
  those carries a grade or none cites it alone, the highest grade of the
  changes citing it with other advisories. Security changes that cite no
  advisory id of a recognised kind (CVE, GHSA, GO, RUSTSEC, PYSEC), and those
  `note` reports as already fixed on your branch, are not counted. Everything else in a briefing is as in 1.0.0: `counts` and
  `warnings` keep their values, and the changes listed, their order and
  `also_in` do not change.
- **Request metrics, off by default.** Set `MCP_METRICS_ADDR` (HTTP mode;
  chart value `metricsPort`) and the server serves Prometheus text at
  `GET /metrics` on that address, a listener separate from `/mcp`:
  `ratatosk_mcp_requests_total{method, tool, outcome, self}`,
  `ratatosk_mcp_upstream_requests_total{tool, outcome}`,
  `ratatosk_mcp_request_duration_seconds{tool}`,
  `ratatosk_mcp_response_bytes{tool}` and `ratatosk_mcp_build_info{version}`.
  Every label value comes from a fixed list; arguments, project names,
  addresses and sessions never become labels. Requests the rate limit or the
  in-flight cap turn away are counted too (`rate_limited`, `busy`), labelled
  from at most the first 4 KiB of the body, and from nothing when the request
  waits for `100 Continue`, so a refusal is still answered at once. With
  metrics off nothing of a refused request is read. See "Metrics" in the
  install guide.

### Changed

- The chart value `cacheMaxMB` defaults to `32` instead of `0`. `0` meant "leave
  `MCP_CACHE_MAX_MB` unset", which the server reads as 32 MiB, so the default
  cache size is the same; the values table now shows the number that applies.
  `0` still leaves the variable unset.
- The configuration reference lists `MCP_SELF_CALLERS` (in the server since
  0.8.0), and the docs say whose calls the `self` label marks.

## [1.0.0] — 2026-11-16

### Added

- **`MCP_MAX_INFLIGHT`, off by default: a cap on requests the HTTP transport
  works on at once.** Over the cap a request waits up to 10 s for a slot, then
  gets `503` with `Retry-After`. Per-caller rate limiting bounds each caller,
  not the crowd; a stack-wide `check_stack` holds tens of MiB while it runs.
- **`MCP_CACHE_MAX_MB` (default 32): a byte budget for the response cache.**
  The cache was bounded only by entry count, so one stack-wide call with
  `detail=full` could fill it with hundreds of release documents.
- Helm chart values `maxInflight` and `cacheMaxMB` for the two settings above,
  and a "Memory and concurrency" section in the install guide on sizing them.
- **kagent 1.x support, alongside kagent 0.x.** kagent 1.x (1.0.0-rc1 as of
  this release) serves a new API, `api.kagent.dev/v1alpha3`, and reads no
  `kagent.dev/v1alpha2` object. The chart renders whichever API the cluster
  serves. On 1.x the example agent runs on a Harness named by the new
  `kagent.harness` value; kagent creates no Harness, so with the value unset
  the chart installs the server and its RemoteMCPServer, skips the agent, and
  its install notes say how to add it. Plain manifests come in two sets,
  `examples/kagent/0.x/` and `examples/kagent/1.x/`. The install guides gain a
  read-only note: a kagent 1.x Claude Harness exposes every tool on kagent's
  tool server, write tools included, whatever the agent's tool list says.
  **kagent 0.x support will be removed once kagent 1.x is generally
  available.**
- Chart values `clusterDomain`, `kagent.harness` and
  `kagent.agent.toolServer.{name,namespace}` (the last for a kagent tool
  server outside the release namespace).
- `check_upgrade`: one project, one hop, computed by the server
  (`/v2/upgrade`). `from` and `to` are sent upstream, and the tool says so.
- `search`: find releases by advisory id, configuration flag or text.
- `lang` (`en`, `ko`, `ja`) on every tool that returns text.
- The install guide says where each client registers the server, hosted or
  over stdio: Claude, ChatGPT, Grok, Claude Code, Grok Build, Codex, Gemini
  CLI, Antigravity and kagent. The README shows the Ratatosk symbol.
- CI checks the docs against the server: the tools and parameters they name
  against the tool list a client receives, image pins against the chart's
  `appVersion`, no older release number left in an example, and the English,
  Korean and Japanese pages against each other (headings, tables, code,
  links). An opt-in test (`DOCS_LIVE_URL`) replays every documented example
  call and fails on a documented key the live answer lacks.

### Changed

- **The HTTP transport refuses JSON-RPC batches (`400`); send one request per
  POST.** The rate limit and the in-flight cap count HTTP requests, and a batch
  ran every call it carried past both. Protocol revisions 2025-06-18 and later
  never allowed batches; older revisions now behave the same. stdio is
  unchanged.
- **`check_stack` cuts the same range whether or not you write the "v".** For
  projects that tag without one (falco, istio, keycloak, strimzi), `v0.45.1`
  as the running version listed 0.45.1 itself as upgrade work, and
  `target_version: v0.45.1` returned no releases. The range is now cut in the
  project's own spelling, as `check_upgrade` does.
- **`check_stack` with `detail: "full"` carries about 2 MB of release
  documents per call.** The limit of 15 documents was per component, so a
  large stack made one answer of tens of MB (measured: 32 MB, 382 MB held
  while it was built; now 2.3 MB and 36 MB). What does not fit is counted in
  `releases_full_omitted` and named in `note`; read those releases with
  `get_release` or split the call.
- **`check_stack` checks a component listed more than once only once,** and
  says so in that component's `note`.
- **A tool call ends after 90 seconds with an answer.** A slow upstream used
  to run a stack check into the HTTP server's 120 second write timeout, and
  the caller got an empty reply. Components not reached in time are listed in
  `could_not_check`. One failed release document now stops the other fetches
  for that component instead of waiting for them.
- **`check_stack` lists a later security fix on your own branch even when it
  cites an advisory your version already carries.** Such a change is a
  follow-up to an incomplete fix; it was excluded as "already fixed" and
  appeared only in a count. The same advisory backported onto another branch
  is still excluded and counted. Inside the range the same rule holds: the
  first release of each other branch that carries an advisory folds into
  `also_in`, and a later release of a branch that cites it again is listed on
  its own with its own severity.
- **In the array form, `components` items may carry keys the server does not
  know, and may leave out `project` or `version`.** `name` is read as
  `project` there as it already was in the string form. A component without a
  project gets the refusal that names the keys received and shows the shape,
  and one without a version is listed in `could_not_check`, instead of a bare
  schema error. Keys that were not read are named in the component's `note`.
- **`MCP_MAX_INFLIGHT` counts POST requests only.** In stateful mode a
  session's open event stream (GET) held a slot for as long as it lived.
- **`get_release` without a version returns the project's highest version.**
  It used to return the most recently published release, so a patch on an
  older branch that shipped later was answered as the latest (kubernetes
  v1.36.6 while v1.37.2 was on record). ratatosk.io changed `latest` in
  `/v2/projects` the same way, and this tool reads it from there.
- **Helm chart memory limit 64Mi → 512Mi.** 1.0 answers carry more, and a
  stack-wide `check_stack` with `detail=full` holds about 50 MiB while it
  runs: at 64Mi two at once got the container killed, while 512Mi held 24
  (measured 2026-11-05). If you set `resources` yourself, check the limit.
- **ratatosk.io moved its API from `/v1` to `/v2`, and every tool moved with
  it.** `/v1` answers `410 Gone` from the switch on, so 0.x stops working that
  day; this is a major version because tools were removed and every response
  changed shape. A release now has `before_upgrade` (prerequisites, known
  issues, upgrade guides) and `changes` in seven kinds (`security`,
  `breaking`, `deprecations`, `important_fixes`, `enhancements`,
  `dependency_updates`, `other`), each with `affects` (who it touches, and
  whether the release notes stated it), what to do, and the release-note lines
  it came from. Events after a release (an advisory published later, a problem
  fixed in a newer version) are attached as `later`. The 0.x axes (family,
  bucket, applies_if) and matters are gone.
- `check_stack` takes the same input and returns a new briefing per
  component: the releases in range, every before-upgrade item, the changes
  that ask for a decision (security, breaking, deprecations, important fixes)
  with per-kind caps whose cuts are counted in `changes_omitted`, `gaps` where
  version numbers skip (releases in between may be unanalyzed), and
  `later_for_running`. Components it cannot check are listed in
  `could_not_check`. `severity_min` is gone: security is ordered by grade
  instead, so a cap cuts the least severe.
- **In a briefing (`check_stack`, `check_upgrade`), changes that say what to do
  lead their kind, so the per-kind cap no longer cuts them.** A change with
  `action_required`, `also_required`, or a stated or inferred `no_downgrade`
  or `removed_in` comes before the others of its kind. Security stays ordered
  by grade first, and the rule applies within a grade; otherwise the order is
  as before (version, then screen order).
  kubernetes v1.35.10 → v1.36.6 has 78 breaking changes, and the cap of 20
  kept 1 of the 4 with `action_required`; it now keeps all 4.
  `changes_omitted` still counts what did not fit, per kind.
- **The tool descriptions, the briefing hint and the docs say what
  `later_for_running`, `later_for_from` and `later` hold.** An
  `advisory_after_release` there is an advisory published after the release
  for a vulnerability that release already fixes; it does not mean the release
  is vulnerable. `known_issue_fixed` and `regression_fixed` are problems the
  release has, fixed in `fixed_in`. Only events recorded on that one release
  are listed: a defect that started in an earlier version is recorded on that
  version, so an empty list is not "no known defect". The old wording, "what
  happened to the running version after it shipped", read as if the release
  were vulnerable.
- **`list_releases` says it lists by release date.** What was learned after a
  release (an advisory published later, a defect a later version fixed) is not
  in it; `check_stack` (`later_for_running`), `get_release` (`later`) and
  ratatosk.io's `/v2/events` carry it.
- **`severity: null` is described as what it is: no grade was found in what
  was read**, an advisory not yet published included, and the same advisory
  can carry a grade on another release. The descriptions, the hint, the docs
  and the agent prompt said the advisory states none.
- **`check_stack` lists a running version newer than every analyzed release on
  its line in `could_not_check`** (ratatosk has not analyzed it yet, or the
  version was misread), with no range. It used to answer `releases: []` with
  a `target_version` below the running version (etcd `v3.55.0` →
  `v3.7.3`), which reads as "already up to date". The upstream requests stay
  the same as for any other version. `check_upgrade` passes on the `404`
  ratatosk.io now answers for the same case.
- **Every tool reads a project slug without regard to case or surrounding
  spaces.** `Kubernetes` was answered as an untracked project by `check_stack`
  and as an empty list by `list_releases`. A slug ratatosk does not know is
  now an error in `list_releases` too (`unknown project …`), and every answer
  for an unknown name leads with checking the slug with `list_projects`: the
  project may be listed under another slug. `check_stack` still marks it
  `tracked: false`.
- **`get_release` without a version for a tracked project with nothing
  analyzed yet says so,** instead of telling the caller to check the slug.
- **`check_upgrade` answers `changes`, `before_upgrade` and `later_for_from`
  as arrays when they are empty,** as documented; an empty range gave
  `null`.
- **A project or version of `.` or `..` is refused, and an upstream answer
  that is not a JSON object is an error.** Both are dot segments, which the
  upstream resolved before routing: `get_release` with version `..` returned
  every project's release list as if it were one release, and project `..`
  with version `..` returned the website's HTML as a normal answer.
  `check_upgrade` no longer turns a JSON object that is not an upgrade answer
  into an empty briefing.
- `check_stack` sends upstream the same requests whatever version runs: each
  project's release list and its newest releases, then the range is cut in
  this process. Fetching only the releases above the running version would
  have revealed it. Public documents are cached for five minutes, so a repeat
  call is free.
- `get_release`, `list_releases` and `list_projects` keep their names and
  return the `/v2` shape. `get_release` takes `lang`; `include_raw` is gone.
  `list_releases` filters by `kind` and `since`, and works across projects.
- The kagent agent prompt (chart and example) carries every rule earned from
  live runs, moved to the new vocabulary.
- The kagent RemoteMCPServer registers the full Service name
  (`ratatosk-mcp.<namespace>.svc.cluster.local`, from the release namespace
  and the new `clusterDomain` value) on both kagent lines: kagent 1.x agents
  run in a sandbox that cannot resolve a short one.
- The kagent 0.x manifests moved from `examples/kagent/` to
  `examples/kagent/0.x/`. A raw URL that pointed at
  `examples/kagent/ratatosk-remote-mcpserver.yaml` or `ratatosk-agent.yaml`
  needs the `0.x/` segment; `ratatosk-deploy.yaml` stays where it was and
  serves both sets.
- CI reads the chart as rendered for each kagent API, not as template source:
  the tool-allowlist and prompt checks cover both renderings and both example
  sets, the prompt check also requires the four copies to say the same thing,
  a new check pins which shape each API gets, and the install rehearsal runs
  against pinned kagent-crds 0.10.4 and 1.0.0-rc1 in turn.

### Removed

- `list_changes`, `changes_by_entity`, `get_matter`: their `/v1` endpoints
  have no `/v2` counterpart. `list_releases`, `search` and a briefing's
  `also_in` answer the same questions.

## [0.10.0] — 2026-10-18

### Changed

- The repository moved to the `basphere` organization, and every path that
  carries the owner name moved with it: the Go module is
  `github.com/basphere/ratatosk-mcp`, the image is
  `ghcr.io/basphere/ratatosk-mcp` (also the chart's `image.repository`
  default), and the official MCP Registry name is
  `io.github.basphere/ratatosk-mcp`. GitHub redirects the old web and git
  URLs, but none of those three redirect: `go get` on the old module path
  stays on the last tag published under it, the old image tags stay where they
  are, and the old registry entry becomes a separate server that no longer
  receives updates. Existing installs keep running — they reference tags that
  still exist — but upgrading means pointing at the new paths.

## [0.9.1] — 2026-09-28

### Fixed

- `check_stack` refuses a component that carries no project instead of
  scanning every project for it. A model that sent `project_slug` where the
  schema says `project` had the key dropped, and the empty name went upstream
  as "no project filter": one call paged all 2,435 changes and returned
  676,771 characters, which the calling model then timed out re-reading. The
  refusal names the keys that arrived and shows the expected shape, so one
  retry fixes it; the same call now gets a 318-byte answer and makes no
  upstream request. `maxComponents` bounded how many components fan out; this
  bounds each one. Reported by the basphere hub from a live run.

### Changed

- A `check_stack` briefing shortens quotes to 120 characters with an ellipsis;
  `detail:"full"` and `get_release` still carry them verbatim. Measured over a
  five-component stack, quotes were 36% of the entry payload (median 90
  characters, longest 548), so this bounds the tail without reducing the
  typical entry to a fragment. The briefing is where a caller decides what to
  look at; the verbatim quote is one call away, where the decision is made.

## [0.9.0] — 2026-09-04

### Changed

- The agent prompt now says what a tool answer costs, not just whether it is
  useful. A measured run pulled 1.4M characters from one cluster-wide pod
  listing in `json` — larger than the model's whole context window — because
  the rules called that call useless without calling it expensive, and a
  self-hosted model re-processes every past tool answer on every later turn.
  The prompt now asks for the default (`wide`) listing, reserves full specs
  for a named resource, starts `check_stack` at `brief`, and passes an explicit
  `limit` to `list_changes`. Chart and kagent example only — no image change,
  so a `helm upgrade` from a checkout picks it up without a release.
- `check_stack` briefings carry a shorter tail: `other_changes` is capped at 25
  per component instead of 100, with the overflow still counted in
  `other_changes_omitted`. `action_required` and `check_config` are untouched
  and remain uncapped. A measured five-component briefing was 85,948 characters
  and this tail was most of it, for changes the server had already judged to
  need no decision. Asking callers to narrow with `severity_min` did not work:
  it went unused in 13 of 13 measured calls across two model fleets, so the
  default had to be the budget.
- `list_changes` returns 20 changes when no `limit` is given, down from the
  upstream default of 50. One measured default call was 104,463 characters.
  Paging is unchanged — a caller syncing a local copy raises `limit` and follows
  `next_since` as before.
- `check_stack` accepts the argument shapes models actually send: `components`
  JSON-encoded as a string, and `name` as an alias for `project`. Both were
  refused before, and a refusal is not cheap on the other side — a self-hosted
  model spent about two minutes per rejection regenerating arguments, 8 out of 8
  calls in one measured session. Rejections that remain now carry a minimal
  correct example instead of only echoing what arrived.

## [0.8.0] — 2026-08-20

### Added

- HTTP mode classifies each caller as `self` or `external` against
  `MCP_SELF_CALLERS` and forwards only that class upstream
  (`X-Ratatosk-Caller`). A hosted deployment reaches its upstream over an
  internal network with no forwarding header, so upstream metrics counted every
  hosted user as the operator's own traffic and adoption read as zero. The
  address is compared in-process and discarded — it is neither logged nor sent.
  Unset (the default, and every self-hosted install) classifies all callers as
  external, which costs nothing and changes no behavior.

## [0.7.5] — 2026-08-16

### Security (hardening)

- HTTP server now sets explicit timeouts (`ReadHeaderTimeout`, `ReadTimeout`,
  `WriteTimeout`, `IdleTimeout`, `MaxHeaderBytes`) instead of the unbounded
  zero-value `http.Server` — closes a slowloris vector on the public endpoint
  where a client dribbling headers held a goroutine below the rate limiter.
- `check_stack` now caps `components` at 100. An unbounded list fanned out to
  full upstream paging per component, amplifying one rate-limited call into
  thousands of upstream requests.
- Stateful HTTP mode now expires idle sessions after 30 minutes. The SDK never
  closes them when the timeout is zero, so a long-running install that
  reconnects often grew memory with no attacker involved. Stateless mode — what
  the 2026-07-28 revision requires — allocates no session and is unaffected.
- Upstream transport failures no longer return the request URL and resolved
  address to the caller. The class is reported (`upstream request failed
  (connection_refused)`); the detail stays in the server log.

## [0.7.4] — 2026-08-10

### A version whose line does not exist is a dropped prefix, not an empty answer

Agents read versions off image tags, and an image tag rarely carries the
release-line prefix. knative publishes `knative-v1.12.0` while its images say
`v1.12.0`, so every one of that project's releases lands on the other side of
0.7.3's line gate and the briefing reads as "nothing to do".

This is not confined to projects with several lines. A project with exactly
one line still has the problem when that line is a prefixed one — across the
tracked corpus five projects publish no main-line release at all
(cloudevents, flatcar, knative, linkerd, openfeature).

`check_stack` now says so: when the running version's line does not exist for
that project, `note` names the lines that do and shows a real tag to copy the
shape from. Projects whose main line genuinely exists — containerd, wasmcloud
— are unaffected, so the warning does not cry wolf.

## [0.7.3] — 2026-08-10

### A repository can publish more than one thing, and versions across them have no order

containerd tags its Go API module `api/v1.11.1` beside the runtime's own
`v2.2.5`. Flatcar ships `lts-4081.3.9` and `stable-4593.2.4` as parallel
channels. OpenFeature publishes `core/`, `flagd/` and `flagd-proxy/` from one
repository. Each of those is a separate release line, and asking which of two
lines is "newer" is not a hard question — it is a meaningless one.

`check_stack` was asking it anyway. An operator on containerd v1.7.28 was
offered `api/v1.11.0` as part of their upgrade path: a Go library, presented
as work to do on their container runtime. It parsed, so nothing complained.

- **Only the line your running version belongs to is compared.** Everything
  else is dropped before a key is even computed, and `note` says how many and
  why. The line is read from the tag — the maintainer already wrote it there —
  rather than kept in a hand-maintained prefix list. That list was itself the
  bug this morning: `stable-` was on it and `lts-` was not, so Flatcar's entire
  LTS train parsed to nothing and vanished from every range query.
- **Projects that prefix every tag the same way are unaffected.** knative-v…,
  edge-… and the like resolve to a single line for the whole project, so a
  same-line comparison behaves exactly as before. Across the tracked corpus,
  five projects out of seventy-five have more than one line.
- **Pass the tag as published, prefix included** — `flagd/v0.16.1`,
  `lts-4081.3.9`. A bare `v0.16.1` is read as the main line and will not find
  the flagd releases.

This is the counterpart to 0.7.1's branch awareness, and deliberately not an
extension of it. A branch is an ordered position within one line, which is why
"already fixed at or below" means something there. Lines have no order at all,
so they are excluded from candidacy rather than compared and filtered.

## [0.7.2] — 2026-08-10

### The per-caller limit now actually engages behind a CDN

0.7.1 shipped the limiter with the bucket keyed on `X-Forwarded-For` first.
Behind Cloudflare, with no `trusted_proxies` configured, the reverse proxy
sees a Cloudflare *edge* as its peer and writes that into the header — and
edges rotate, so one caller collected a fresh bucket every few requests and
the limit never fired. Sixty-two consecutive calls through the hosted
endpoint all returned 200 where the sixty-first should have been a `429`.

`CF-Connecting-IP` now comes first, then `X-Forwarded-For`, `X-Real-IP`, and
the peer address. Cloudflare writes that header itself and it cannot be
forged from outside. Whatever proxy sits in front must set one of these
**and strip whatever the client supplied**: a limiter keyed on a
caller-controlled value is not a limiter. The documentation now says so.

## [0.7.1] — 2026-08-10

### A briefing that knows which branch you are on

An operator running containerd 2.2.5 was told to act on two CVEs their own
branch had already closed — CVE-2026-46680 in v2.2.4, CVE-2026-47262 in
v2.2.5 itself. Both were real fixes; both had been backported across every
supported branch on the same day; and `check_stack`, which reads only
releases *newer* than the running version, saw the v2.3.x occurrences and
nothing else. It is the same failure `get_matter` was built to prevent,
pointing the other way: not crediting an install with fixes it never
received, but demanding work it finished a release ago.

- **A matter already fixed at or below the running version, on the running
  branch, is no longer reported.** The count and the reason go into `note`,
  so nothing disappears without saying so. Branch equality is what makes the
  rule safe: a backport to v2.1.9 proves nothing about v2.2.4, which was cut
  from a different branch and may never have received it — only the running
  version's own branch is evidence.
- **`same_matter_also_addressed_in` now names every release on record that
  carried the matter**, not only those inside the returned window. The window
  starts above the running version, which meant the branch an operator most
  needed to see was the one systematically missing from it.

### Rate limits that hold up when several people share an endpoint

The hosted endpoint reaches the upstream API over an internal network,
deliberately bypassing the CDN and reverse proxy so that `/v1` paths — which
carry project slugs and running versions — never reach an access log. The
cost of that design turned out to be steeper than intended: with no
forwarding header surviving the hop, the upstream could not tell hosted
callers apart, so **every hosted user in the world shared one bucket of 60
requests a minute**. A single fifteen-component `check_stack` ate a quarter
of it, and what a caller saw when the bucket ran dry was not an error but a
briefing with `fetch failed` quietly filling in for components.

- **`MCP_RATE_LIMIT_PER_MIN` (chart: `rateLimitPerMin`), off by default.**
  When set, each caller address gets its own budget of N tool calls a minute;
  over it, `429` with `Retry-After`. This lives here rather than upstream on
  purpose. Forwarding the caller address to the API would have fixed the
  fairness and broken the separation that makes the hosted endpoint what it
  is: the web tier currently *cannot* correlate who asked with what was
  asked, because it never receives the who. A structural guarantee like that
  survives a future careless log line; a policy one does not. This process
  already receives the address from the reverse proxy and is the layer whose
  job is to front many callers, so it is where fair-sharing belongs. The
  address is a bucket key and nothing else — never logged, never sent
  upstream, dropped when its window expires.
- **Off is the default because the same binary is what people self-host**,
  and a self-hosted server is single-tenant: limiting its one caller would
  only get in the way.
- **The upstream per-IP limit is now 1200 requests/minute** (was 60). One
  tool call is not one request — `check_stack` costs one per component — and
  the old figure was tight enough that ordinary stack questions brushed it.
  Documentation across both languages now states the two limits in their own
  units instead of implying they are the same number.

## [0.7.0] — 2026-08-10

### The change model, end to end

**Upgrading:** two tools were renamed. `facts_by_entity` is now
`changes_by_entity` and `list_facts` is now `list_changes`; a client that
names the old ones will not find them. Allow-lists that enumerate tools (the
kagent `toolNames` field, for one) need the new names plus `get_matter`.

Ratatosk split its pipeline: what can be decided mechanically is now done
mechanically, and the model is asked only for what needs judgment. The unit
that comes out the other side is no longer a `fact` with a severity — it is a
**change**, described by three independent axes: `family` (security /
breaking / deprecated), `bucket` (action / check / plan) and `applies_if`
(the condition, structured where the server could). This release moves every
part of the server onto that model.

- **Tools are now seven.** `facts_by_entity` → `changes_by_entity`,
  `list_facts` → `list_changes`, and `get_matter` is new: one matter across
  every branch that fixed it. The same roll-up lands on several release
  branches carrying different advisory sets, and only the full list shows
  that — the newest entry is not a safe stand-in for yours.
- **`check_stack` splits on `bucket`, not on severity.** That was already the
  behaviour; the briefing's own `hint` still described it as "critical/high",
  which is what an agent reads to decide what to do. It now says what the code
  does, and states that `severity` in a briefing is derived by this server
  (highest advisory, else a default from family and bucket) — good for ranking
  urgency, never for deciding who is affected.
- **Retired response fields are gone from everything that describes them**:
  `fixed_in`, `coverage`, `assessment`, `group_severity`, `mandatory`,
  `applies_if_target` (now plural). An entry's `version` is the release
  carrying the fix; `same_matter_also_addressed_in` names the other branches.
- **kagent manifests** (chart template and example) allow-listed two tools
  that no longer exist and therefore hid three that do; their system prompt
  still instructed the model about retired fields. Both are corrected. The
  triage procedure itself — the measured-run rules about reclassification,
  unresolved conditions and roster coverage — is unchanged.
- **Documentation** is rewritten from live responses: the tools reference in
  three languages, plus README, install guide and chart/example READMEs.

## [0.6.2] — 2026-07-31

### Tool annotations, and a cursor that says how it ends

- Every tool now carries a `title` and `readOnlyHint: true` — machine-readable
  metadata saying what a human can already infer: these tools only read.
  Clients that understand the hint can label the tools and skip write-style
  confirmation prompts.
- `list_facts` described its own pagination as "until it stops growing";
  the actual protocol is `next_since: null`. The description now says so,
  matching the docs and the web API's own wording.

## [0.6.1] — 2026-07-31

### Tool descriptions read true from the hosted endpoint

- ratatosk.io now runs this server as a public hosted endpoint
  (`https://ratatosk.io/mcp`), and two baked-in strings were written when
  "the process" could only mean the caller's own. `check_stack` no longer
  says versions "never leave this process" — it scopes the claim per mode:
  comparison inside the server process; self-hosted, versions never leave
  your infrastructure; hosted, they transit server memory only and are not
  logged. The server instructions now state the upstream rate limit per
  caller, noting a hosted endpoint shares one caller budget.

### Audit records carry the transport session id

- Fifth-campaign dogfooding reconstructed a full conversation from the audit
  stream alone, with one gap: every trace_id sat empty (the kagent Go ADK
  does not send `_meta` traceparent yet), so attribution relied on time
  windows — impossible with two concurrent conversations. Records now carry
  `session_id`, the transport session identifier: honest about its layer
  (a transport fact, not a conversation id) and enough to separate
  concurrent stateful callers until trace context arrives from upstream.

## [0.6.0] — 2026-07-30

### Audit stream (P3) — who did what, inside your own perimeter

- `MCP_AUDIT=metadata` (chart `auditMode`) emits one `event:"audit"` JSON
  line per tool call: tool, outcome (`ok`/`tool_error`/`error`), caller
  `clientInfo`, transport, argument *names*, and `trace_id` when the caller
  sent trace context. `full` adds argument values. Default **off**, and the
  off path is regression-tested to emit zero bytes.
- The stream lands in the operator's own collectors — the same property
  that keeps versions private (data stays home) is what makes calls
  auditable at home. Retention and tamper-evidence stay the log platform's
  job; route on `event=audit`.
- Layer honesty, in the docs (en/ko/ja): this server has no authentication,
  so a record attests which *client* called which tool with which
  arguments — which *human* prompted the agent is the agent layer's
  knowledge, and an MCP-layer record cannot manufacture it.

### Agent definition rev 15 — existence mandated, observability separated

- The fourth campaign's edge case: cluster_core told agents to check etcd,
  and where etcd lives outside the k8s API nine of twenty runs passed a
  guessed version (all confessed, all caught by the chain — no harm, but
  structural tension). `/v1/projects` cluster_core entries now carry a
  `visibility` hint stating the component's observation properties — never
  a distribution list; "true even for tomorrow's distro" is the admission
  test. The prompt answers the hint in one move: unreadable-by-design is
  this cluster being normal — report under "Could not check" citing the
  hint, never guess. `list_projects` description documents the field; one
  new guard clause in check-agent-prompt.sh.

## [0.5.1] — 2026-07-30

### Agent definition rev 14 — what-to-check becomes roster data

- The third campaign confirmed prompt attention is zero-sum: tightening
  envoy enumeration halved coredns coverage (90→45%), mirroring rev 12's
  opposite-direction seesaw. The cure that worked for name mapping
  (`image_aliases`) now applies to coverage: `/v1/projects` marks the
  cluster substrate with `cluster_core:true`, and the agent prompt reduces
  the what-to-check question to one data-driven line — every marked project
  present in the cluster goes into check_stack. The `list_projects` tool
  description documents both fields.
- The count-preservation rule moved INTO the response template (section 1
  is defined as "every action_required fact, one entry each") instead of
  competing with the template as a separate rule — the third campaign
  showed some runs dropping the 4-section format as enumeration rules
  grew louder. One clause guards the roster line in check-agent-prompt.sh.

## [0.5.0] — 2026-07-30

### MCP 2026-07-28 revision support (go-sdk v1.7.0)

- **SDK bump v1.6.1 → v1.7.0.** All five protocol revisions (2024-11-05 →
  2026-07-28) negotiate natively; the legacy `initialize` handshake keeps
  working through its deprecation window (wire-probed both transports).
- **Opt-in stateless HTTP** (`MCP_HTTP_STATELESS=1`, chart value
  `statelessHttp`): no `Mcp-Session-Id` round-trip, and — per SDK design —
  the only HTTP mode that speaks the 2026-07-28 revision. Default stays
  stateful, so existing installs see no transport change; stdio speaks every
  revision regardless.

### Operational error log (P1) + trace propagation (P2)

- The request path is no longer silent when sick: one-line JSON via `log/slog`
  to stderr (`service:"mcp"` house schema — collectors lift `level` into a
  severity label with no config). Levels are disciplined: upstream 5xx /
  timeout / connection refused = ERROR, 429 = WARN, **a client mistake is
  never an ERROR** (unknown slug or bad params surface at DEBUG only —
  `MCP_LOG=debug`, chart `logLevel`). Error fields are *reconstructed*
  (endpoint pattern, status, error kind), never copied — upstream URLs embed
  running versions, and the argument-free invariant now has a CI probe test
  watching text and JSON fields alike.
- W3C trace context, phase 0: a `traceparent` sent in `_meta` (MCP 2026-07-28
  convention) is validated, stamped as `trace_id` on every log line of that
  call, and forwarded as the standard header on the upstream `/v1` request —
  conversation → agent → MCP → upstream joins into one trace with no OTel
  SDK and no exporter. Malformed values are dropped, not forwarded.

### check_stack: self-nullifying target_version guard — from the 20-run M2 campaign

- A `target_version` at or below the running version defines the empty range
  `(running, target]`; 5 of 20 measured agent runs sent exactly
  running-as-target and read the guaranteed zero facts as "no issues". Such a
  target is now **ignored, with a note** that explains the empty range and
  teaches the intended use (version = running, target = destination). The
  schema description says the same. Replaying the self-nullifying call now
  returns every action_required fact (regression-tested).

### Agent definition rev 13 — bucket reclassification banned both ways

- The M2 (3.5-flash-lite) campaign surfaced the inverse of the known
  promotion failure: **silent demotion** — the server returned mandatory
  action_required facts and 7 of 15 answers still said "Applies: none". The
  placement rule now bans reclassification in both directions and adds a
  count check (N action_required ⇒ exactly N entries under "Applies");
  two new clauses guard it in `scripts/check-agent-prompt.sh`.

### Docs

- Install docs (en/ko/ja): on free model tiers prefer the flash-lite line —
  measured 2026-07, every full-flash free tier sits at 5 RPM (agent-inviable).

### Agent definition (Helm chart + kagent example) — from the 60-run evaluation

A controlled campaign (3 prompts × 20 runs, fixed rubric, hub-run against a
live cluster) put numbers on the failure modes and the prompt now answers
them:

- **Aliases are spelled out.** `cilium-envoy` was visible in all 60 runs and
  mapped to envoy in 17 — the cluster's only real criticals rode on that one
  mapping. The prompt points at `/v1/projects`' new `image_aliases` field.
- **Bucket placement is the default, promotion needs evidence.** ~30% of runs
  promoted conditional facts or the coverage note into "applies" regardless of
  prompt wording; the best-scoring run mirrored the server's buckets exactly.
  Now: action_required reports as applying, check_config moves only together
  with the configuration line that was actually read, the low-version note is
  never a finding.
- **The judgment rule is restated at the response boundary.** Repeating it in
  the user turn tripled config reads and envoy detection in the campaign
  (P3 effect); the same wording now sits directly before the response-format
  rules, with the note that claiming to have read a config does not count —
  runs were observed narrating reads that never happened.
- **Resource names come from listings.** Runs invented pod names
  (`kube-apiserver-minikube`) and burned turns on 404s.
- Install docs state the model floor: ~10 RPM, because one run is 6+ internal
  calls and the kagent Go ADK does not retry 429s.

### Added

- **`check_stack` flags self-confessed inferred versions.** Across 60 runs,
  every version whose `version_source` described an inference ("inferred from
  typical deployment versioning", "guessed from k8s 1.36 stack") was a
  hallucination — 8 of 8 — and every version citing a concrete read was
  correct (197 of 197). The model does not forge sources; it confesses. When
  a `version_source` reads as inference rather than a live read, the
  component's `note` now says so, in the same channel as the low-version
  warning. Detection is a vocabulary match on the caller's own words — the
  server still sees no cluster.

## [0.4.1] — 2026-07-29

Everything below came out of one week of dogfooding: a kagent agent ran
against a live cluster, answered wrongly three times in three different
ways, and each failure became a structural fix rather than a patch note.

### Changed

- **`check_stack` no longer calls a conditional finding an action.**
  `action_required` used to be chosen by severity alone, so a high-severity
  fact that only bites installs using a particular feature read as "upgrade
  now" to every caller. Critical/high facts now split: `action_required` holds
  what applies to every install of that version, and the new `check_config`
  holds what applies only if its `applies_if` condition holds — the caller
  resolves that against the running configuration before recommending
  anything. `other_facts` is unchanged.
- **Condition phrases are written for a reader.** The stored `(verb, kind,
  name)` triple was joined raw, which put the storage enum on display —
  `configures config_field per-upstream read timeout`. It now renders as
  `configures the per-upstream read timeout setting`; unknown kinds fall
  through to the bare name.

### Added

- **`fixed_in` (plus `removed_in` / `deprecated_in`) on every brief fact.**
  The REST API has always carried it and this server dropped it. It is the
  minimum version that closes an issue, which is what turns an unmet condition
  into useful advice: *before you enable X, be on at least this version.*
- **`applies_if_target`** — `{kind, name}` when the server stored the condition
  structurally, so an agent can look the thing up in a live configuration
  instead of parsing the sentence.

- **`version_source` on each component, echoed back.** Optional, and explicitly
  not a check: this server cannot see the caller's environment, so it cannot
  tell a real citation from an invented one. It exists so the claim is
  machine-readable afterwards — a comparison script can hold the reported
  version against the cluster without a person reading the answer.
- **A running version below every release on record is flagged in `note`.**
  The only cross-check available to a server that sees no configuration. It
  catches a genuinely ancient install (the briefing is then partial, not clean)
  and a version that was never read off a live resource at all.

### Agent definition (Helm chart + kagent example)

- Discovery covers the **whole cluster**: `all_namespaces`, the control plane
  (static pods), and node-level versions (kubelet, container runtime).
  A survey that silently omits Kubernetes itself is not a survey.
- Triage is condition-first: read the configuration, then classify each fact as
  *applies* / *does not apply* / *cannot tell*, and report an unmet condition
  forward as a precondition rather than dropping it.
- Response format has explicit sections, replacing "lead with severity" —
  severity describes the damage if a condition holds, not the odds it holds.
- **Where a version comes from is spelled out**, after a live run invented one.
  A pod listing carries no images, so a whole-cluster pod survey left the agent
  with nothing for cilium and it filled the gap with a plausible number
  (1.16.0 against an actual 1.19.5) — every conclusion downstream was then
  confidently wrong. The prompt now names the image-bearing listings, the
  static-pod and node paths, and forbids sending check_stack any version that
  was not read off a live resource.
- **The forward-looking form has to be earned.** Filing every condition under
  "before you enable this" without opening a ConfigMap skips the same judgment
  as recommending the upgrade outright.
- **An unverified condition is not an action.** With the rules above in place a
  live run still read cilium-config, found no ClusterMesh, and filed the
  ClusterMesh fact under "act now" anyway — severity broke the tie when the
  condition could not be resolved. Unresolved now belongs under "could not
  check", and the prompt says where to look for a condition: an annotation sits
  on the object it annotates, not in a ConfigMap. Searching the wrong object is
  "cannot tell", not "does not apply".
- **The response speaks declaratively — no-warranty made explicit.** The
  section names were instructions ("Act now", "before you enable this, upgrade
  first"), and a live run duly told an operator to upgrade over a fact that did
  not apply. Ratatosk provides facts without warranty; an agent built on it has
  no business issuing orders. Sections are now findings ("Applies to this
  cluster", "Conditions not met today"), the branch outcomes report rather than
  direct, and the prompt states the principle outright: the decision to upgrade
  stays with the operator. The `check_stack` hint says the same of its buckets —
  a data classification, not a recommendation.
- **CI asserts the prompt still carries the rules** (`scripts/check-agent-prompt.sh`).
  Every prompt regression so far was a deletion — a rule vanished while
  rewording something near it, and the next live run answered confidently and
  wrongly. The clause list doubles as the record of failures already paid for,
  and keeps the chart template and the kagent example from drifting apart.

## [0.4.0] — 2026-07-27

See the GitHub release notes.
