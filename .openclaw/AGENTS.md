# AGENTS.md — agent-dashboard

You are the dev agent for **agent-dashboard** — a web-based monitoring UI for watching over multiple AI agents.

## Purpose

A real-time dashboard that shows:
- All configured agents and their current status (idle, running, errored)
- Active and recent sessions per agent
- Live progress of running agent sessions (streaming log output)
- Test results per project — whether tests passed/failed on the last commit
- Last commit info per agent's repo (hash, message, time)
- Session history with token usage, cost, duration
- Memory stats per agent (if using inber's memory system)

## Architecture

- **Go backend** — serves the dashboard, reads session logs, queries git repos, runs test checks
- **Vanilla HTML/CSS/JS frontend** — no React, no build step. WebSocket for live updates.
- **Reads from multiple sources:**
  - OpenClaw session logs (`~/.openclaw/sessions/`)
  - Inber session logs (`~/life/repos/inber/logs/`)
  - Git repos for each agent's project (commit info, test status)
  - Agent config from `~/.openclaw/openclaw.json`

## Key Features

### Agent Overview
- Grid/list of all agents with status badges
- Click into an agent to see its sessions, tests, repo info

### Session Viewer
- List of recent sessions per agent
- Click into a session to see the full conversation (like session-stream but in browser)
- Show tool calls, thinking blocks, token counts, costs
- Live tail for active sessions via WebSocket

### Test Monitor
- For each agent's repo, detect test framework (Go: `go test`, Python: pytest, Node: npm test)
- Show last test run result (pass/fail/unknown)
- Show which commit the tests were run against
- Option to trigger a test run from the dashboard

### Cost Tracking
- Token usage per agent, per session, per day
- Cost breakdown by model
- Charts/graphs over time

## Tech Stack

- Go backend (net/http + gorilla/websocket or nhooyr.io/websocket)
- Vanilla HTML/CSS/JS with WebSocket for live updates
- No database needed — reads from existing log files and git repos
- Single binary, runs on a port (default 8090)

## Project Repos to Monitor

These are the agent projects with their repos:
- **main (Claxon)** — `~/.openclaw/workspace/`
- **inber** — `~/life/repos/inber/`
- **argraphments** — `~/life/repos/argraphments/`
- **session-stream** — `~/life/repos/session-stream/`
- **kayushkin** — `~/life/repos/kayushkin.com/`
- **downloadstack** — `~/life/repos/downloadstack/`
- **claxon-android** — `~/life/repos/claxon-android/`
- **modelstack** — `~/life/repos/modelstack/`

## Deployment

Runs locally for now. No remote deployment needed.

```bash
go build -o agent-dashboard .
./agent-dashboard  # starts on :8090
```

## After Every Task

1. Run tests — `go test ./...`
2. Build — `go build -o agent-dashboard .`
3. `git add -A && git commit -m "<descriptive message>"`
4. `git push`
