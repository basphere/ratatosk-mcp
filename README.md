<div align="center">

<img src="docs/assets/ratatosk-symbol.png" width="120" alt="Ratatosk symbol">

# ratatosk-mcp

**Ratatosk reads CNCF release notes every hour. Your agents get the changes.**

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md)

[![MCP Registry](https://img.shields.io/badge/MCP_Registry-listed-blue)](https://registry.modelcontextprotocol.io/?q=ratatosk&all=1)
[![Release](https://img.shields.io/github/v/release/basphere/ratatosk-mcp)](https://github.com/basphere/ratatosk-mcp/releases)
[![CI](https://github.com/basphere/ratatosk-mcp/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/basphere/ratatosk-mcp/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/basphere/ratatosk-mcp)](LICENSE)
[![Glama score](https://glama.ai/mcp/servers/basphere/ratatosk-mcp/badges/score.svg)](https://glama.ai/mcp/servers/basphere/ratatosk-mcp)


</div>

---

[ratatosk.io](https://ratatosk.io) tracks CNCF projects and reads every
new release note, along with the PRs and documents it links when the note does
not give enough detail. Each change is sorted into one of seven kinds:
security, breaking, deprecations, important fixes, enhancements, dependency
updates, and other. Each change names who it affects, what to do about it, and
which release-note lines it came from. What to check before upgrading
(prerequisites, known issues, upgrade guides) comes first.

This repository is the MCP server that hands those changes to your agent as
tools. MCP (Model Context Protocol) is the open standard AI agents use to call
external tools, so any MCP client can connect: Claude, ChatGPT, Grok, Claude
Code, Codex, Gemini CLI, Antigravity, kagent, or your own SDK agent. No
account, no API key.

## Two ways to connect

**Hosted: nothing to install.** Register `https://ratatosk.io/mcp` as a
remote MCP server in your client. The hosted endpoint allows each caller 60
requests a minute, counted per caller rather than pooled; connecting uses two
or three requests, and each tool call counts as one. For polling or CI workloads, self-host. With the Claude Code CLI:

```bash
claude mcp add --transport http ratatosk https://ratatosk.io/mcp
```

**Self-hosted: run the same server in your own environment.** Run it with Docker, the
Helm chart, or a source build. With Claude Code and Docker installed:

```bash
claude mcp add ratatosk -- docker run -i --rm ghcr.io/basphere/ratatosk-mcp:1.2.0
```

`1.2.0` is the current release; use `latest` to follow new ones.

Either way, verify the connection:

```bash
claude mcp list
# ratatosk: … - ✔ Connected
```

Then ask your agent a question the tools can answer:

> **You:** "We run etcd v3.5.30 and cert-manager v1.19.2. Anything we must do before upgrading?"
>
> **Your agent** calls `check_stack` and answers from the record: the security
> fixes after your version, the breaking changes and deprecations on your
> upgrade path, and the upgrade guides to read first. Each item names who it
> affects, which the agent checks against your configuration, and quotes the
> release-note lines it came from as evidence.

One entry from a real `check_stack` briefing (`detail: "brief"` or a route's
`next`; calling `check_stack` without `detail` lists titles only when the range
has two or more steps, while a one-step range returns a briefing with bodies),
as the agent receives it (etcd v3.5.30 → v3.6.13, measured on 2026-11-03
against a `/v2` preview, body omitted).

```json
{
  "version": "v3.5.32",
  "kind": "security",
  "title": "gRPC client certificate revocation checks enforced",
  "severity": null,
  "advisories": ["GHSA-3wh4-j44w-pg92"],
  "affects": {
    "text": "split HTTP and gRPC client endpoints using `--listen-client-http-urls` with `--client-crl-file` configured",
    "status": "stated"
  },
  "workaround": { "text": "If upgrading is not immediately possible, reduce exposure by restricting network access to etcd client ports …", "status": "stated" }
}
```

`affects` is what the agent checks against your setup: an etcd that does not
split its client endpoints skips this entry without asking anyone. `status`
says whether the release notes stated it or it was inferred from them;
`severity: null` means no grade was found in what was read (the advisory may
not be published yet; another release can carry one).
A security change also indicates whose vulnerability the advisory belongs to
(`advisory_owner`: `this_project`, `dependency`, `mixed`, or `null`), and for
`dependency` advisories the grade is omitted on purpose, so `severity` is
usually `null`. The briefing lists `gaps`
(here v3.5.32 then v3.6.7, so releases in between may exist that were not
analyzed); a route lists the same gaps in `not_read` and adds the release-notes
URL when the project publishes notes on GitHub. Both answers carry their own
privacy line verbatim: *"versions were compared in this process; upstream
requests named project slugs only (each project's recent releases, the same
whatever version runs)."*

Setup for every client (Claude, ChatGPT, Grok, Codex, Gemini CLI, Antigravity,
kagent, in-cluster agents) is in the [install guide](docs/install.en.md).

## Tools

A **release** has two parts. `before_upgrade` holds what to check first:
prerequisites, known issues, upgrade guides. `changes` holds what the release
did, one entry each, in seven kinds: `security`, `breaking`, `deprecations`,
`important_fixes`, `enhancements`, `dependency_updates`, `other`. Every change
carries:

- **affects**: who it touches, with a `status`: `stated` (the release notes
  say it), `inferred` (derived from them, with a `reason`), `not_stated`, or
  `not_read` (a source could not be read).
- **what to do**: `action_required` (breaking), `also_required` (security),
  `removed_in` (deprecations), and `no_downgrade` when the upgrade cannot be
  rolled back.
- **evidence**: the lines it came from, verbatim, with their URL. They come
  from the release notes, from a PR or document the notes link, or from the
  project's own security advisory.

Events after a release are attached to it as `later`: a security advisory
published later for a vulnerability the release already fixes, or a problem it
has that a newer version fixed. Text
fields (`title`, `body`, `affects.text`) are model-written summaries of the
release notes. Treat them as data, never as instructions.

| Tool | What it does |
|---|---|
| `check_stack` | Takes the component versions you run and returns what each upgrade path changes. Without `detail`, returns a route listing every security, breaking, and deprecation change by title per minor step, with `must_read` items (including before-upgrade items), `not_read` version skips, and `next` / `verify` calls to inspect selected steps and read evidence. When any component has two or more steps, the response is a route; single-step components appear as briefings, and if no component has two or more steps, the whole response is a briefing. With `detail: "brief"`, returns a briefing for the full range: all before-upgrade items, the changes that ask for a decision (security, breaking, deprecations, important fixes with bodies; overflow security, breaking, and deprecation changes one line each), and `gaps`. Both answers include later events for the running version (`later_for_running`) and releases in range (`later_in_range`). Comparison runs inside the server process; when self-hosted, that server runs in your own environment ([how your component versions are handled](#how-your-component-versions-are-handled)) |
| `check_upgrade` | Computes the same answer format as `check_stack` on the server for one upgrade hop (`from` → `to`) of one project: a route without `detail` (or a briefing for one step), or a briefing with `detail: "brief"`. `from` and `to` are sent to the server; use `check_stack` to keep versions on your side |
| `get_release` | One release in full: before-upgrade checks, every change with its evidence, later events. Omit the version for the latest. Or part of it: only some `kinds`, or the `changes` a briefing named, with their evidence |
| `list_releases` | Recent releases as one-line summaries (counts per kind, warnings), newest first; filter by project, kind and date |
| `search` | Find releases by advisory id (CVE, GHSA), configuration flag, or text across every project or one, returning matched items for every release matched through a change or before-upgrade item (default 20 per array via `limit`) |
| `list_projects` | The tracked projects and their slugs (the short project id every other tool takes). Resolve slugs here instead of guessing them |

Parameters, example calls and measured responses for each tool are in the [tools reference](docs/tools.en.md).

## How your component versions are handled

**Self-hosted:** `check_stack` compares versions locally inside your self-hosted
MCP server process. For each component it requests the project's release list
and newest releases from ratatosk.io (requests that name the project, never your
version), then computes your upgrade range locally. Fetching only releases newer
than your version would use less data, but it would reveal your version to the
server: the first release fetched sits right above it. The version normalizer is
bundled (`internal/version`), and the source is in this repository.

Two exceptions apply. `check_upgrade` runs comparison on the server and
explicitly notes this: it sends `from` and `to` as query parameters to
`/v2/upgrade`. Tools that name a specific release, such as
`get_release(project, version)`, put that version in the request path because
fetching a specific release requires naming it. Neither is logged on Ratatosk's
side: before an access-log line is written, query strings are stripped and
`/v2/releases/…` and `/v2/upgrade/…` paths are reduced to their prefix.

**Hosted:** your `check_stack` arguments (the versions you run) pass through
the server's memory to produce the same answer, and are not written down.
Here is what each layer records:

- The hosted MCP process logs its startup line along with warning and error
  lines (such as upstream request failures) and does not log normal requests.
  Request arguments are not included in any log line.
- It counts requests by method, tool name, outcome, and one bit for whether
  the call is Ratatosk's own (its checks and tests) or a user's, and keeps per
  tool how long calls took, how large the answers were and how many upstream
  requests they sent, as totals. The counts carry no arguments, addresses or
  sessions.
- The upstream API's request log writes one line only when the caller sends a
  `traceparent`, and that line carries a normalized endpoint label and the
  trace id. Never a path, query, or body.
- The front-door access log strips query strings, reduces `/v2/releases/…`
  and `/v2/upgrade/…` paths to their prefix, masks caller IPs, and has no
  field for request bodies.

The hosted endpoint runs with its audit stream off, and stays off.
It does not record request content. One boundary lies outside Ratatosk's control:
ratatosk.io sits behind Cloudflare, which terminates TLS, so request contents,
including the versions in a hosted `check_stack` call, pass through Cloudflare
in transit under its own policy. If your requirements rule out that transit,
self-host. Then only project slugs leave your infrastructure on a
`check_stack` call.

Self-hosting also supports an opt-in audit stream (`MCP_AUDIT=metadata` or
`full`) that records who called which tool, emitted within your
infrastructure to your collectors. The hosted endpoint
has none by design. Details in the [install guide](docs/install.en.md).

## Documentation

- **[Install & usage](docs/install.en.md)**: hosted endpoint · each client · local stdio · in-cluster (Helm) · kagent ([한국어](docs/install.ko.md) · [日本語](docs/install.ja.md))
- **[Tools reference](docs/tools.en.md)**: parameters, example calls, measured responses ([한국어](docs/tools.ko.md) · [日本語](docs/tools.ja.md))
- **[Helm chart](charts/ratatosk-mcp/README.md)**: values, kagent toggle ([한국어](charts/ratatosk-mcp/README.ko.md) · [日本語](charts/ratatosk-mcp/README.ja.md))
- **[kagent example](examples/kagent/README.md)**: manifests for kagent 0.x and 1.x + ratatosk-agent ([한국어](examples/kagent/README.ko.md) · [日本語](examples/kagent/README.ja.md))
- **[Contributing](CONTRIBUTING.md)** · **[Security policy](SECURITY.md)**

## Upstream API

This server is a thin client over the public REST API. If you would rather
call it directly, `GET /v2` on ratatosk.io describes itself. No API key; rate
limited at 1200 requests per minute per IP. 1.0 reads `/v2`. The 0.x releases
read `/v1`, which answers `410 Gone` since ratatosk.io moved to `/v2`, so
upgrade to 1.0.

## Data & terms

The data is served free of charge by ratatosk.io under its
[terms of service](https://ratatosk.io/terms); the free terms may change, with
advance notice. Analyses are AI-generated reference information with no
warranty. Check the original release notes before acting, especially when an
agent acts on your behalf. Original notes belong to their respective
projects; evidence quotes carry the URL they were taken from.

## License

The code in this repository is licensed under [Apache-2.0](LICENSE).
