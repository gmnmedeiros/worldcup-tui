# worldcup-tui

A Go TUI showing a single dashboard of live and upcoming FIFA World Cup
matches with emoji flags, live scores, and goal/card events, powered by the
Sofascore API.

**Read `docs/PLAN.md` before implementing anything** — it contains the full
architecture, data flow, endpoint reference, dashboard mockup, and the
step-by-step implementation order. This file only captures the standing rules.

## Stack & Key Decisions (do not relitigate)

- **Go**, module path `github.com/gabrielmedeiros/worldcup-tui`
- **Bubble Tea + Lipgloss** (Charmbracelet) for the TUI; single dashboard screen
- **`bogdanfinn/tls-client`** with a Chrome profile for all Sofascore HTTP —
  plain `net/http` gets 403 (TLS fingerprint blocking at the CDN, verified).
  **As of 2026-06-11, Chrome TLS impersonation is necessary but no longer
  sufficient**: every host/profile returns `403 {"reason":"challenge"}` unless
  the request also sends the header `x-requested-with: XMLHttpRequest` (verified
  in the spike — the header alone flips 403→200). Send it on every API request.
- **Adaptive polling**: ~30s live tick only while a match is in progress or
  kickoff is within ~10 min; ~5min schedule tick otherwise
- **Rich match cards**: score, clock, round, plus goal scorers and cards from
  the incidents endpoint
- World Cup = `uniqueTournament` id **16**; fallback season id **58210**

## Sofascore API Rules

- Base URL: `https://api.sofascore.com/api/v1` — no API keys
- Be polite: ~0.3s delay between paginated requests, ~0.15s between detail
  requests; exponential backoff on 429/503; never hammer on errors
- Error mapping: 403 access denied, 404 not found, 429/503 rate limited,
  5xx server error
- On rate limit/failures the UI keeps showing the last good data with a
  "stale" indicator — never crash the dashboard on a fetch error

## Code Style

- Standard Go project layout: `main.go` + `internal/{sofascore,domain,flags,ui}`
  (see PLAN.md for the exact file map)
- `gofmt` always; run `go vet ./...` before considering a step done
- No global state; pass the client/config explicitly
- All Sofascore fetches run as `tea.Cmd`s returning messages — never block
  `Update`/`View`
- Pure functions for anything testable without HTTP: event→Match mapping,
  live-minute clock, flag lookup, tick scheduling decision

## Testing

- `go test ./...`
- Unit tests use recorded JSON fixtures in `internal/sofascore/testdata/`
  (captured from the real API during the spike — keep them, don't regenerate
  on every run)
- HTTP-layer tests use `httptest.Server`; TLS impersonation itself is only
  verifiable against the real API

## Gotchas

- Emoji flags are double-width and England/Scotland/Wales use Unicode tag
  sequences — use `go-runewidth` for card padding, never `len()` on strings
- Sofascore pagination: loop `/events/{last|next}/{page}` until
  `hasNextPage == false`, dedupe events by `id` across directions
- Live minute is computed client-side from `time.currentPeriodStartTimestamp`
  + period base; `status.description` covers HT/FT/pens
- Kickoff times are unix UTC (`startTimestamp`) — render in the user's local
  timezone
