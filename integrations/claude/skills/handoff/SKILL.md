---
name: handoff
description: Save this session's state as a baton handoff for a named task, with the task's docs, so a later session on any machine or agent can continue it. Use on /handoff, when the user asks to save or hand off the session, or before a long session ends. Also "/handoff @task done" (finish a task) and "/handoff fork NEW" (split off a new task).
argument-hint: "[@task] [done|fork NEW] [notes]"
allowed-tools: Bash(baton *)
---
<!-- managed by baton integrate: edits are overwritten by baton update -->

Arguments: $ARGUMENTS

Current tasks of this project:
!`baton tasks`

Run `baton` from the project root as is, without `cd`. Never write files
under the baton root yourself: pass bodies on stdin.

A handoff is a briefing for the next session, not a record of this one. The
test for every line: without it, would the next session make a mistake or
lose real time? If not, leave it out. The next session can read the repo and
git itself.

## 1. Pick the task

The `@task` from the arguments; else the task this session worked on; else a
short kebab-case name for the work, in English (`@api-refactor`). If several
fit, ask. Other words in the arguments say what the next session is for:
write the handoff for that.

## 2. Write the handoff

Start from `baton show @task` (skip for a new task), but rewrite it, do not
append: every old line passes the test again. Drop finished work, steps
ticked `[x]`, decisions that are now visible in the code, and what git,
CLAUDE.md/AGENTS.md, README<!-- tips -->, tips<!-- /tips --> or docs hold.

```bash
baton save @task --title "Short title" <<'HANDOFF'
## Goal
...
HANDOFF
```

- Sections: Goal, State, Next steps; Decisions, Context, Verify only when
  they pass the test (`baton template` describes them).
- Up to 2000 characters; that is a limit, not a target. One fact per bullet,
  under 200 characters.
- State: where things stand now, above all what git does not show.
- Next steps: `1. [ ] ...` in order, then at most 5 `- Later: ...` bullets.
- Decisions: what still binds the next steps, with the reason, one line each.
  The user's answers in chat go here as their substance, not as quotes.
- Context: traps and failed approaches the next session would repeat.
- Point, do not copy: `path:line`, a commit, a URL, `[[doc-id]]`<!-- tips -->, a tip ID<!-- /tips -->.
- `--title` (any language) is the subject, not the current step: `skills and
  docs rewrite`, not `Next: update the VPS`.
- No passwords, tokens or personal data, here or in docs.

If baton warns, fix the body and save again.

## 3. Docs: usually none

A doc is for text a listed next step needs that is not in the repo, is
costly to recreate and does not fit in the handoff. Most sessions add none.

- Look at `baton docs list @task` first: update a doc rather than add one.
  No numbered series (`decisions-2`, `review-3`).
- Save conclusions, not raw material: open findings of a review, the numbers
  of a benchmark. No logs, command output, session reports, or scripts that
  are easy to write again.
- Temporary paths (`/tmp`) are wiped: what passes this rule moves to a doc.
- `--origin user` is only for a text the user gave to be followed as written
  (a plan, rules, a spec): copy it as is. Everything else is `--origin agent`.
- Link each doc from the step or decision that needs it as `[[doc-id]]`.
- Clean up: merge or delete the agent's docs no next step needs. The user's
  docs, and docs of unknown origin (`baton docs show` prints it), change only
  with the user's consent: name the stale ones in the report.

```bash
baton docs new @task --title "Open review findings" --origin agent <<'DOC'
...
DOC
baton docs edit @task ID < new-body.md   # replaces the whole body
baton docs delete @task ID
```

Doc ids are English: pass `--id` when the title is in another language.
<!-- tips -->

## 4. Tips: usually none

For a non-obvious trap that would help sessions on other tasks too (a
misleading error, a flag that does not work). Check `baton tips search WORDS`
first; a wrong tip: save the new one, then `baton tips supersede OLD NEW`; one
this session confirmed: `baton tips verified ID`. One fact per tip, `--global`
if not specific to this project:

```bash
baton tips new <<'TIP'
---
title: One-line summary, under 70 characters
when: situation in which it applies
keywords: [up, to, eight]
origin: session
---
Tip: what to do.
Why: what happens otherwise and why.
Verify: a quick command or check that proves it still holds.
TIP
```

`origin`: `session` (found here), `failure` (an error hit), `web` (docs),
`user` (the user said so).
<!-- /tips -->

## Modes

- `@task done`: save a final handoff if anything changed, then `baton done @task`.
- `fork NEW`: save the current task, then `baton save @NEW --from parent`.
- Also: `baton history @task [N]`, `baton restore @task`, `baton rename OLD NEW`.
  Run `dashboard`, `service`, `auth`, `update`, `integrate`, `config` only
  when the user asks.

## Report

In a few lines: the task name, docs added, changed or deleted, the user's
docs that look stale, anything of value that was not saved, and that
`/pickup @task` (or `baton pickup <project> @task` from any directory)
continues it.
