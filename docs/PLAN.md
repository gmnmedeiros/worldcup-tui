# World Cup Games Tracker TUI — Plan

A standalone Go TUI showing a single dashboard of current (live) and upcoming
FIFA World Cup matches, with emoji flags and live score/incident updates,
powered by the Sofascore API. The scraping know-how is ported from a proven
Python Sofascore scraper.

## Decisions (aligned 2026-06-11)

| Decision | Choice |
|---|---|
| Location | Standalone repo (`~/Developer/worldcup-tui`) |
| TUI stack | Bubble Tea + Lipgloss (Charmbracelet) |
| Data access | Native Go client with Chrome TLS impersonation (`bogdanfinn/tls-client`) |
| Polling | Adaptive: ~30s while matches are live (or near kickoff), ~5min idle |
| Match detail | Rich cards: scores, clock, round, plus goal scorers and cards via incidents |

## What we reuse from the reference scraper

The Python `SofascoreClient` proves out everything risky; we port the logic,
not the code:

| Python source | Lesson / logic ported to Go |
|---|---|
| `client.py` module docstring + `_get()` | Sofascore blocks plain HTTP clients via **TLS fingerprinting** at the CDN (verified: plain `curl` to the WC endpoint returns 403). Chrome impersonation bypasses it; no API keys needed. Base URL `https://api.sofascore.com/api/v1`. |
| `client.py` `STATUS_EXCEPTIONS`, `_raise_for_status` | Map 403 → access denied, 404 → not found, 429/503 → rate limited, 5xx → server error; back off and retry on rate limit / server errors. |
| `client.py` `PAGE_DELAY` / `DETAIL_DELAY` / `_sleep` | Polite inter-request delays (~0.3s pages, ~0.15s details). |
| `client.py` `get_season_events()` | Schedule fetch: paginate `/unique-tournament/{tid}/season/{sid}/events/{last\|next}/{page}` until `hasNextPage` is false; dedupe by event id. |
| `client.py` `get_current_season_id()` + interactor fallback | Resolve season from `/unique-tournament/16/seasons` (first = latest); hardcoded fallback season id `58210` if that call is denied. |
| `parsers/football.py` `extract_match()` | Exact response shape: `homeTeam`/`awayTeam` (`name`, `nameCode`), `homeScore.current`/`period1`/`period2`, `status.type` (`notstarted` / `inprogress` / `finished`) + `status.description`, `roundInfo`, `startTimestamp`, `winnerCode`. |
| `sports/football_tournaments.py` | Registry pattern → constants: World Cup `uniqueTournament` id **16**. |

Not ported: proxy rotation, message-queue publishing, web-framework settings,
pregame form, venue/referee enrichment — server-side scraping concerns the TUI
doesn't need.

## New endpoints (beyond what the reference scraper uses)

- `GET /sport/football/events/live` — all currently live football events;
  filter by `tournament.uniqueTournament.id == 16`. Drives the live tick
  (score, status, clock) with a single request regardless of match count.
- `GET /event/{id}/incidents` — goals, cards, substitutions, periods for one
  event. Called per live match on each live tick to render scorers/cards.

Live match clock: live events expose `time.currentPeriodStartTimestamp` and
`status.description`; minute = period base (0' / 45' / 90' / 105') +
`(now - currentPeriodStartTimestamp) / 60`, clamped, with HT/FT/pens rendered
from `status.description`.

## Architecture

```
worldcup-tui/                      (new standalone repo, Go module)
├── go.mod                         # github.com/<user>/worldcup-tui
├── main.go                        # flag parsing, tea.NewProgram(...).Run()
└── internal/
    ├── sofascore/
    │   ├── client.go              # tls-client session (Chrome profile), GET + error mapping,
    │   │                          #   polite delays, backoff/retry
    │   ├── types.go               # Event, Team, Score, Status, Incident, Season (API structs)
    │   └── api.go                 # Seasons(), SeasonEvents() (paginated), LiveEvents(), Incidents()
    ├── domain/
    │   ├── match.go               # Match domain model + FromEvent() mapping (port of extract_match)
    │   └── clock.go               # live-minute computation
    ├── flags/
    │   └── flags.go               # country alpha-2 → emoji flag (regional indicators) +
    │                              #   special cases (England/Scotland/Wales tag sequences, fallback ⚽)
    └── ui/
        ├── app.go                 # Bubble Tea model: Init/Update/View, adaptive tick scheduling
        ├── dashboard.go           # LIVE / UPCOMING / RECENT sections, match cards, incidents lines
        └── styles.go              # lipgloss styles (live = red accent, upcoming = dim, etc.)
```

### Data flow

```mermaid
flowchart LR
    subgraph Sofascore API
        A["/unique-tournament/16/seasons"]
        B["/unique-tournament/16/season/{sid}/events/last|next/{page}"]
        C["/sport/football/events/live"]
        D["/event/{id}/incidents"]
    end
    subgraph worldcup-tui
        CL[sofascore client<br/>tls-client Chrome impersonation]
        S[Schedule store<br/>all WC matches]
        L[Live overlay<br/>scores, clock, incidents]
        UI[Bubble Tea dashboard]
    end
    A -->|once at startup,<br/>fallback 58210| CL
    B -->|schedule tick ~5min| CL
    C -->|live tick ~30s| CL
    D -->|live tick, per live match| CL
    CL --> S --> UI
    CL --> L --> UI
```

### Adaptive polling (Bubble Tea)

- Two message types: `scheduleTickMsg` and `liveTickMsg`, each re-armed via
  `tea.Tick` from `Update`.
- **Schedule tick (~5min):** refresh the full season event list (paginated
  `last` + `next`); rebuilds UPCOMING/RECENT and catches schedule changes.
- **Live tick (~30s):** armed only when any match has `status.type ==
  inprogress` **or** kickoff is within ~10 minutes. Fetches `/events/live`
  (filtered to tournament 16) and `/event/{id}/incidents` for each live match.
  When nothing is live and no kickoff is imminent, the live tick is not armed
  — only the slow schedule tick runs.
- Fetches run in `tea.Cmd` goroutines; results come back as messages so the
  UI never blocks.
- On 429/403: exponential backoff, keep showing last data with a `stale —
  last updated HH:MM:SS` footer indicator instead of crashing.

### Emoji flags

- World Cup teams are national teams; Sofascore team objects carry
  `country.alpha2`. Emoji flag = two regional-indicator runes from alpha-2.
- Special cases without alpha-2 flags: England 🏴󠁧󠁢󠁥󠁮󠁧󠁿, Scotland 🏴󠁧󠁢󠁳󠁣󠁴󠁿, Wales 🏴󠁧󠁢󠁷󠁬󠁳󠁿
  (Unicode tag sequences), keyed by team name/`nameCode`. Unknown → ⚽.
- Note: flag emoji render terminal-dependent (iTerm2/Ghostty fine; some
  terminals show letter pairs). Cards are width-padded accounting for
  double-width emoji (`go-runewidth`).

### Dashboard layout (single screen)

```
 🏆 FIFA World Cup 2026 — Knockout Stage          updated 14:32:05
┌─ LIVE ────────────────────────────────────────────┐
│ 🇧🇷 Brazil      2 – 1  France 🇫🇷                   │
│    78' · Quarter-final                            │
│    ⚽ 23' Vinicius   ⚽ 67' Rodrygo                │
│    ⚽ 51' Mbappé     🟨 70' Tchouaméni             │
├─ UPCOMING ────────────────────────────────────────┤
│ 🇩🇪 Germany     vs     England 🏴󠁧󠁢󠁥󠁮󠁧󠁿                 │
│    Tomorrow 16:00 · Semi-final                    │
├─ RECENT ──────────────────────────────────────────┤
│ 🇦🇷 Argentina   3 – 1  Spain 🇪🇸    FT              │
└───────────────────────────────────────────────────┘
 q quit · r refresh
```

- LIVE: all in-progress matches, rich cards with incidents.
- UPCOMING: next matches sorted by kickoff, local timezone, round name.
  Scrollable if they overflow the viewport.
- RECENT: last few finished matches with final score (compact, one line).
- Keys: `q` quit, `r` force refresh.

## Implementation steps

1. **Spike — verify the 403 bypass from Go.** Init the repo/module, add
   `bogdanfinn/tls-client`, hit `/unique-tournament/16/seasons` and the season
   events endpoint with a Chrome profile. This is the only real project risk;
   prove it before building anything else.
2. **Sofascore client package** — typed GET wrapper, error mapping,
   backoff/retry, polite delays; `Seasons`, `SeasonEvents` (paginated +
   dedupe), `LiveEvents`, `Incidents`.
3. **Domain mapping** — `Match` model from raw events (port of
   `extract_match` field selection), live-minute clock, incident
   filtering (goals + cards only).
4. **Flags package** — alpha-2 → emoji, GB-nation special cases.
5. **Dashboard UI on static fixture data** — Bubble Tea model, sections,
   cards, styles; recorded JSON fixtures from the spike as input.
6. **Wire live data + adaptive polling** — schedule/live ticks, async
   fetch commands, stale/error states.
7. **Polish** — config flags (poll intervals, season override), README,
   `go vet` / `golangci-lint`.

## Testing

- Unit tests with recorded JSON fixtures (captured during the spike):
  event → `Match` mapping, live-minute computation, incident filtering,
  flag mapping (incl. England/unknown fallback), adaptive-tick decision
  function (pure: matches → next tick kind/interval).
- Client HTTP layer tested against `httptest.Server` for pagination,
  dedupe, and error mapping (TLS impersonation itself is only verifiable
  against the real API — covered by the spike).

## Out of scope

- Multiple screens / match drill-down view
- Other tournaments or sports (though the client is naturally generic)
- Notifications, persistence, historical stats
- Proxy rotation (single-user polite polling shouldn't need it)
