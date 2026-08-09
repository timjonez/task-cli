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
- **Always pass `--json`** when scripting or parsing results (lists, show, create, status). Human tables are for people.
- Issue ids are always `KEY-N` (e.g. `ENG-12`), never bare numbers.
- Description = problem statement; comments = work log as work progresses.
- Do not invent project keys — list projects or ask.
- Confirm before `project rm --force` or bulk deletes.
- On failure with `--json`, read stderr: `{"error":"...","code":"not_found|conflict|invalid|not_empty|archived|error"}`.

## Commands

```bash
taskcli --json project create <KEY> <name> [-d desc]
taskcli --json project list [--all]
taskcli --json project show|rename|archive|unarchive <KEY>
taskcli project rm <KEY> [--force]          # force cascades issues

taskcli --json create <KEY> <title> [--status ...] [--priority ...] [--due today|tomorrow|+Nd|YYYY-MM-DD] [-l label]... [-d desc]
taskcli --json list [KEY] [--status open|all|...] [--priority ...] [-l label] [--overdue] [--due today|week] [--all]
taskcli --json show <ISSUE> [--no-comments]
taskcli --json edit <ISSUE> [--title ...] [-d ...] [--priority ...] [--due ...|none] [--add-label ...] [--rm-label ...]
taskcli --json start|done|cancel|reopen <ISSUE>
taskcli --json issue status <ISSUE> <status>
taskcli issue rm <ISSUE>

taskcli --json comment add <ISSUE> -d "body"   # or -F file / -F -
taskcli --json comment list <ISSUE>
taskcli --json comment edit <id> -d "body"
taskcli comment rm <id>

taskcli --json label list
taskcli label rm <name> [--force]
taskcli --json db path | version
```

Top-level aliases: `create`, `list`, `show`, `start`, `done`, `cancel`, `reopen`.  
Global flag: `--json` (stdout = data, stderr = errors).

## Typical flow

```bash
taskcli --json project create ENG Engineering
taskcli --json create ENG "Ship OAuth" --priority high --due today -l backend
taskcli --json list ENG
taskcli --json start ENG-1
taskcli --json comment add ENG-1 -d "Need PKCE"
taskcli --json done ENG-1
```
