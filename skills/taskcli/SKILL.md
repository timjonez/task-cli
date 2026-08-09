---
name: taskcli
description: >
  Use when managing local projects/issues with the taskcli CLI (Linear/Jira-lite
  on SQLite). Triggers: taskcli, track work, create issue, project key ENG-12,
  list open issues, comment on issue, mark done.
---

# taskcli

Local Linear/Jira-style tracker. Binary: `taskcli`. DB: `$XDG_DATA_HOME/taskcli/taskcli.db` (or `~/.local/share/taskcli/taskcli.db`). Override: `--db` / `TASKCLI_DB`.

**Model:** Project (`KEY`) → Issue (`KEY-N`) → labels + comments.  
**Status:** `backlog` | `todo` | `in_progress` | `done` | `cancelled` (default list = open only).  
**Priority:** `none` | `low` | `med` | `high` | `urgent`.

## Rules

- Prefer `taskcli` over inventing todos in chat when the user wants tracked work.
- Issue ids are always `KEY-N` (e.g. `ENG-12`), never bare numbers.
- Description = problem statement; comments = work log as work progresses.
- Do not invent project keys — list projects or ask.
- Confirm before `project rm --force` or bulk deletes.

## Commands

```bash
taskcli project create <KEY> <name> [-d desc]
taskcli project list [--all]
taskcli project show|rename|archive|unarchive <KEY>
taskcli project rm <KEY> [--force]          # force cascades issues

taskcli create <KEY> <title> [--status ...] [--priority ...] [--due today|tomorrow|+Nd|YYYY-MM-DD] [-l label]... [-d desc]
taskcli list [KEY] [--status open|all|...] [--priority ...] [-l label] [--overdue] [--due today|week] [--all]
taskcli show <ISSUE> [--no-comments]
taskcli edit <ISSUE> [--title ...] [-d ...] [--priority ...] [--due ...|none] [--add-label ...] [--rm-label ...]
taskcli start|done|cancel|reopen <ISSUE>
taskcli issue status <ISSUE> <status>
taskcli issue rm <ISSUE>

taskcli comment add <ISSUE> -d "body"       # or -F file / -F -
taskcli comment list <ISSUE>
taskcli comment edit <id> -d "body"
taskcli comment rm <id>

taskcli label list
taskcli label rm <name> [--force]
taskcli db path | version
```

Top-level aliases: `create`, `list`, `show`, `start`, `done`, `cancel`, `reopen`.

## Typical flow

```bash
taskcli project create ENG Engineering
taskcli create ENG "Ship OAuth" --priority high --due today -l backend
taskcli list ENG
taskcli start ENG-1
taskcli comment add ENG-1 -d "Need PKCE"
taskcli done ENG-1
```
