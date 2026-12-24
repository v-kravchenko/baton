# Changelog

## Unreleased

- A linked git worktree belongs to the project of its main checkout: `save`,
  `show`, `tasks`, `docs`, `pickup` and the rest use that project, and `paths`
  records the main checkout. Projects already created under worktree names
  are not moved; see "Project key" in the README.
- Dashboard: editing a handoff keeps its branch and commit instead of taking
  them from the project directory.

## 0.2.8

- Tips are removed: the `baton tips` commands, the `/tips` skill, the tips
  parts of the other skills and the instruction block, the list in
  `baton show`, the dashboard cards, forms and API, `--no-tips` / `-NoTips`.
  `baton integrate NAME` (also run by `baton update`) removes an installed
  `/tips`. A `tips` line in the config is ignored. Tip files already in the
  root (`<project>/tips/`, `global/`) are left alone; delete them by hand.
- `/handoff` rewritten around one test: would the next session make a mistake
  or lose real time without this line? Old lines pass it again on every save;
  words after `@task` say what the next session is for; no secrets.
- `/handoff` creates docs only for what a listed next step needs, as
  conclusions instead of full text, without numbered series. Answers from
  chat go into Decisions as one line, not into verbatim docs. Agent docs no
  step needs are merged or deleted; stale user docs are only reported.
- `/pickup` reads the docs the handoff links when a step needs them, instead
  of every doc not marked `(agent)`.
- The handoff budget is 2000 characters (was 3000); `baton save` and the
  dashboard warn above it.

## 0.2.7

- Dashboard: projects with no active tasks are hidden by default behind a
  `Hide empty projects` switch, remembered in the browser.
- Dashboard: a task card's Pickup button copies `/pickup @task` for the agent;
  the per-agent buttons in the task panel still copy `baton pickup ...`.
- Dashboard: completed subtasks fold into `Show N completed tasks` under their
  active parent; opened groups are remembered and search shows the matches.

## 0.2.6

- pi integration: `baton integrate pi` writes prompt templates for
  `/handoff`, `/pickup` and `/tips` to `~/.pi/agent/prompts/` and appends an
  instruction block to `~/.pi/agent/AGENTS.md` (`PI_CODING_AGENT_DIR` is
  honored).
- New built-in agent: `agent.pi = pi "/pickup {task}"` (without `agent.*`
  lines the CLI falls back to claude, opencode and pi).

## 0.2.5

- The `/handoff` skill says what the handoff `--title` is for: the subject
  of the handoff, not its current step or state. Task names and doc ids are
  English (`--id` when a doc title is in another language).

## 0.2.4

- Skills rewritten: shorter, with a table of the `baton` commands an agent
  uses (the user-only ones are named). `/handoff` now saves as docs what
  would otherwise be lost: reviews, analyses, research, text files in
  `/tmp`, in full and split by section when long.
- With `tips = off` the `/handoff` and `/pickup` skills no longer mention
  tips: tips parts of the embedded files sit between `<!-- tips -->`
  markers and are cut on install.
- Docs: `baton docs new --origin user|agent`; `docs show` prints the
  origin and `baton show` marks agent docs `(agent)`. Agents edit their own
  docs freely, others only with the user's consent; `/pickup` reads the
  user's docs always and agent docs when the next step needs them.

## 0.2.3

- `tips = off` in the config turns tips off: `baton integrate NAME` (and
  so `baton update`) skips the `/tips` skill or command and the tips lines
  of the instruction block, removing ones it installed; `baton show` and
  the dashboard list no tips, and the dashboard has no Tip tab and answers
  404 to single-tip requests. The `baton tips` commands keep working.
- `baton integrate NAME --no-tips`, `install.sh --no-tips` and
  `install.ps1 -NoTips` write `tips = off`.

## 0.2.2

- Dashboard: handoff Markdown renders GFM tables (alignment, `\|`
  escapes), `~~strikethrough~~` and `![images]`. Images allow
  `data:`, relative and `http(s):` URLs (`javascript:` and other schemes
  stay text); the CSP `img-src` covers them. No new dependencies: the
  renderer still builds DOM nodes, never `innerHTML`.

## 0.2.1

- Dashboard: fenced code blocks are highlighted (go, js/ts, sh, py, json,
  yaml, java, kotlin, diff). Vendored speed-highlight core 2.1.0 (CC0) plus
  a small Kotlin grammar in `internal/dashboard/web/shj/`; the `hl.js` bridge
  keeps the never-innerHTML model. Unknown languages stay plain.

## 0.2.0

- Docs are attached to a task: `<root>/<project>/docs/<task>/<id>.md`. They
  follow the task through done, restore and rename; a fork does not copy
  them. `baton docs list|show|new|edit|delete @task [ID]`; `baton show`
  lists the docs of the task without a `[[id]]` link. Global docs are gone.
- Dashboard: a Docs tab in the task panel (list, `+ Doc`, open, Copy, Edit,
  Delete) instead of the project Docs tab; `[[id]]` and search hits on a doc
  open the task on its Docs tab. `[[task/id]]` links to a doc of another task.
- Migration (by hand): move `<project>/docs/*.md` into `docs/<task>/`. Older
  baton versions do not read docs in subdirectories.

## 0.1.13

- Dashboard: the open panel is part of the URL (`#<pick>/t/<project>/<task>`,
  `/p/` tip, `/d/` doc). Opening a panel is a history entry, so Back
  (on a phone too) closes it; a reload or a shared link reopens it.

## 0.1.12

- Docs: longer, stable text of a project (a plan or rules from the user,
  an agreement) in `<root>/<project>/docs/<id>.md`, linked from a handoff
  with `[[id]]`. `baton docs list|show|new|edit|delete`; `baton show` lists
  the linked docs and `docs show` the tasks that use a doc. No history or
  status; an edit checks the file version.
- Dashboard: a Docs tab, Doc in `+`, a doc panel with Copy, Edit and
  Delete; `[[id]]` opens a task, else a doc, else a tip. Every panel and
  form button row is one button group.
- `/handoff` moves user plans and long unchanged sections into docs;
  `/pickup` reads the linked docs.

## 0.1.11

- The project `home` always lives in the home directory of the machine at
  hand: `pickup` and the dashboard use it without a `paths` entry.
- `baton save` (and `tips new`, `tips search --error`) run without piped
  input no longer hang waiting on the terminal; they exit with a hint.

## 0.1.10

- A handoff saved in the home directory goes to the project `home`, not
  to the user name (`vova`, `root`, ...).
- Dashboard: Copy in a task panel puts the handoff Markdown on the
  clipboard (key `c`); the panel actions form one button group. The
  card button that copies `baton pickup` is now labelled Pickup.

## 0.1.9

- The dashboard writes: `+` in a project header starts a task with a short
  form (title, a name suggested from it, goal, first step) or the full
  editor, or a tip; a task panel has Edit (Markdown with preview and size
  budget), Fork and, per history entry, Restore. Saves go through the same
  store as `baton save` and are marked `by: dashboard`; a file changed
  meanwhile by an agent or a sync is not overwritten.
- Tips in the dashboard: Verified, Refuted (with the reason), Edit with a
  diff before saving, and new tips with `origin: user`.
- Next steps are a checklist (`1. [ ]`); ticking a step in the dashboard
  rewrites the current handoff in place. `/handoff` drops ticked steps,
  `/pickup` starts at the first unticked one.
- Tips are listed newest first (live ones before superseded and refuted) in
  `baton tips list` and the dashboard; before, verified ones came first and
  same-day tips had no order.
- `@task` and `[[name]]` in handoffs and tips link to tasks and tips; keys
  `n`, `e`, `f`; the picked project is remembered; a repeated `# Title` at
  the top of a handoff is not shown twice.
- The dashboard is an installable app (manifest, icons, service worker).

## 0.1.8

- `baton update` from a baton built on Termux (`android/arm64`) downloads
  the `linux_arm64` release instead of failing.
- Shorter handoff template: Goal, State, Next steps (required), then the
  optional Decisions, Context (was Key context and Gotchas), Verify; User
  preferences is gone (stable ones become tips with `origin: user`).
- `baton save` warns about a body over 3000 characters or lines over 200;
  `tips new` about a title over 70 characters or more than 8 keywords.
- `/handoff` asks for a glanceable handoff: current state instead of the
  session story, nothing that git, CLAUDE.md, README or tips already hold.

## 0.1.7

- `obsidian.vault` and `obsidian.folder` (default `baton`) put the root into
  an Obsidian vault as `<vault>/<folder>`; setting both `root` and
  `obsidian.vault` is an error.
- With `obsidian.vault`, the dashboard task and tip panels get an Obsidian
  button (`obsidian://open` link), also in `baton show --json`.
- Frontmatter edited in Obsidian keeps working: block lists (`- a` lines)
  are read, and fields baton does not know (`tags`, `aliases`, nested maps,
  `|` blocks) are kept as written when `save` or a tip status change
  rewrites the file. Before, a block list failed to parse and `save` dropped
  foreign fields.
- Values starting with a YAML indicator (`{width=`, `-Dscreen`, the `-`
  placeholder in `source`) are written quoted, so Obsidian can read the
  properties of every file baton writes.

## 0.1.6

- `baton pickup PROJECT @task "PROMPT"` passes extra instructions to the
  agent (`{prompt}` placeholder, or appended after `{task}`); the pickup
  skill and command follow them after loading the handoff.

## 0.1.5

- Dashboard: a project that is a git repository shows a GitHub/GitLab/git
  icon next to its name linking to the `origin` remote (address in the
  tooltip).

## 0.1.4

- Dashboard: the "baton" title links to All.
- Dashboard: the project header no longer repeats the last handoff age
  (each task shows its own).

## 0.1.3

- Dashboard: project availability on this machine is a green/orange dot at
  the end of the project header instead of a "no directory" chip and
  subtitle.
- Dashboard: a changed `dashboard.public_url` applies without a restart
  (requests to the new host got 421 "unknown Host header"); the old host
  stops being accepted.

## 0.1.2

- Dashboard: Markdown with `**bold**` or `*em*` no longer hangs the page
  (tip and handoff panels stayed at "Loading…").
- Dashboard: bare tip dates show "today"/"Nd ago" instead of hours since UTC
  midnight.
- Dashboard: `*em*` inside `**bold**` renders.
- Dashboard: tip ages use the file time ("5m ago"), like handoffs.
- Dashboard: every history row has View and Diff (Diff is disabled on the
  first version).
- `baton dashboard --background` fails when the port is already taken (e.g.
  by `baton service`) instead of reporting a dashboard that exited.
- Dashboard: fixed a data race on allowed host names during config reload
  (could crash the server); CSRF token compared in constant time; read and
  write timeouts; the login-failure table no longer grows without bound.
- Windows: `baton pickup` refuses to pass arguments with cmd.exe
  metacharacters to a `.cmd`/`.bat` agent shim (BatBadBut).
- systemd unit: `%` and `$` in paths are escaped.
- A `commit` value from a handoff is used with git only if it looks like a
  hash.
- Task names and project keys that are Windows device names (`con`, `nul`,
  `com1`, ...) are refused.
- Atomic writes sync the directory after the rename and replace a stale
  temp file.

## 0.1.1

- Dashboard: redesigned after claude-handoff: project sidebar, project cards
  with fork trees, side panel for tasks and tips, light/dark theme switch.
- Dashboard: pickup buttons only for `agent.*` lines in the config.
- Dashboard: empty lists no longer break the project page (`null` in JSON).
- `baton config init|path`; the install scripts write a commented default
  config.
- `baton integrate NAME` adds `agent.NAME` to the config; `--uninstall`
  removes it unless edited.

## 0.1.0

First release.

- Store: named tasks per project, history with keep-N, done/restore, rename
  (updates forks), forks, sync-conflict detection, atomic writes, per-project
  lock, `baton template`.
- Git: branch/commit in handoffs; staleness report (new commits,
  rebased/missing commit, changed files, dirty tree).
- Paths and pickup: automatic `paths`, `path set|list|prune`, agent
  templates, `pickup --print`; `exec` on Unix, child process on Windows.
- Tips: scored search with simple word forms and `--error` mode; statuses,
  supersede, move between project and global; tip suggestions in `show`.
- Dashboard: project grid, task panel with history and diff, Done/Restore/
  Rename, tip deletion, search, pickup buttons per agent; scrypt password,
  sessions with idle/max expiry, login lockout, Host/Origin checks, CSRF.
- Service: systemd `--user`, launchd, Task Scheduler; `--background/--stop`.
- Integrations: Claude Code skills and opencode commands via
  `baton integrate`.
- `baton update` from GitHub Releases with SHA256 verification;
  `install.sh`, `install.ps1`.
