# Handoff Prompt

Paste the text below to a fresh agent started inside this directory.

---

Implement the worldcup-tui project in this directory. It is an empty git repo
containing only `CLAUDE.md` (standing rules — read it first), `docs/PLAN.md`
(full architecture and design plan — read it second), and this handoff file.

Context you can't see: the plan was derived from a proven Python Sofascore
scraper in another codebase, and all design decisions in PLAN.md's
"Decisions" table were explicitly agreed with me — follow them as written,
don't revisit them. The critical fact: api.sofascore.com blocks plain HTTP
clients via TLS fingerprinting (a plain curl returns 403), and Chrome TLS
impersonation bypasses it. That's why step 1 of the plan is a spike proving
`bogdanfinn/tls-client` works from Go before anything else gets built.

Work through the "Implementation steps" section of docs/PLAN.md in order,
one step at a time:

1. Spike: init the Go module (`github.com/gabrielmedeiros/worldcup-tui`), add
   bogdanfinn/tls-client, and verify you get JSON (not 403) from
   `/unique-tournament/16/seasons` and one season events page. Save the raw
   responses as fixtures under `internal/sofascore/testdata/`. If the spike
   fails, STOP and report — the rest of the plan depends on it.
2. Sofascore client package (typed GET, error mapping, backoff, pagination).
3. Domain mapping (event → Match, live clock, incident filtering).
4. Flags package (alpha-2 → emoji + GB-nation special cases).
5. Dashboard UI on fixture data.
6. Wire live data + adaptive polling.
7. Polish (config flags, README, go vet).

Rules of engagement:
- After each step: run `go vet ./...` and `go test ./...`, give a short
  summary, and propose a git commit for that step. Wait for my confirmation
  before starting the next step.
- Write unit tests alongside steps 2–4 using the spike fixtures (pure
  functions: mapping, clock, flags, tick scheduling).
- Be polite to the Sofascore API: the spike and any live testing should make
  a handful of requests, not loops. Respect the delays in CLAUDE.md.
- Note: the 2026 World Cup season id may differ from the fallback (58210);
  resolve it from `/unique-tournament/16/seasons` and tell me what you find.
- Keep it simple — no features beyond PLAN.md's scope; "Out of scope" means
  out of scope.

Start with step 1 now.
