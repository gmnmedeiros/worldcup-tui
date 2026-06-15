# worldcup-tui

A terminal dashboard of live and upcoming **FIFA World Cup** matches — emoji
flags, live scores and clocks, and goal/card events — powered by the public
[Sofascore](https://www.sofascore.com) API. Single screen, no config, no API
keys.

```
🏆 FIFA World Cup 2026                              updated 17:33:20

 ● LIVE
╭──────────────────────────────────────────────────────────────────╮
│ 🇧🇷 Brazil                    2 – 1                    France 🇫🇷  │
│ 79' · Quarterfinal                                               │
│ ⚽ 23' Vinicius                 ⚽ 51' Mbappé                    │
│ ⚽ 67' Rodrygo                  🟨 70' Tchouaméni                │
╰──────────────────────────────────────────────────────────────────╯

 UPCOMING
 🇲🇽 Mexico                     vs                South Africa 🇿🇦
    Today 16:00 · Group A
 🇩🇪 Germany                    vs                     England 🏴󠁧󠁢󠁥󠁮󠁧󠁿
    Tomorrow 16:00 · Semifinal
    ↓ 6 more

 RECENT
 🇦🇷 Argentina                 3 – 1                     Spain 🇪🇸  FT

q quit · r refresh · ↑/↓ scroll upcoming
```

## Install

Homebrew:

```sh
brew install gmnmedeiros/tap/worldcup-tui
```

Or with Go (requires Go 1.26+):

```sh
go install github.com/gmnmedeiros/worldcup-tui@latest
```

Or build from a clone:

```sh
go build -o worldcup-tui .
./worldcup-tui
```

## Usage

```sh
worldcup-tui [flags]
```

| Flag | Default | Description |
|---|---|---|
| `-season` | `0` | Sofascore season id (`0` resolves the current World Cup season, falling back to `58210`) |
| `-schedule-interval` | `5m` | how often to refresh the full schedule |
| `-live-interval` | `30s` | how often to refresh live scores while matches are in progress |
| `-live-window` | `10m` | begin live polling when a kickoff is within this window |

### Controls

| Key | Action |
|---|---|
| `q` / `esc` / `ctrl+c` | quit |
| `r` | force a refresh now |
| `↑` / `↓` (or `k` / `j`) | scroll the UPCOMING list |

## How it works

- **Sections.** LIVE shows in-progress matches as rich cards with goal/card
  events; UPCOMING lists the next fixtures by kickoff in your local timezone;
  RECENT shows the last few finished results.
- **Adaptive polling.** A slow schedule tick (~5 min) keeps the fixture list
  fresh. A fast live tick (~30 s) runs *only* while a match is in progress or a
  kickoff is imminent, and stops otherwise — so an idle dashboard barely
  touches the network. All fetches run off the UI thread; the screen never
  blocks.
- **Resilience.** On a rate-limit or fetch error the dashboard keeps showing the
  last good data with a `stale` indicator in the header instead of crashing.
- **Access.** Sofascore blocks plain HTTP clients via TLS fingerprinting at the
  CDN. This tool uses [`bogdanfinn/tls-client`](https://github.com/bogdanfinn/tls-client)
  with a Chrome profile, plus an `x-requested-with: XMLHttpRequest` header, to
  reach the API directly — no proxy, no keys.

### A note on emoji flags

Flags are rendered from Unicode regional-indicator pairs, with the GB home
nations (England/Scotland/Wales) as flag tag sequences. These render correctly
in modern terminals (iTerm2, Ghostty, WezTerm); some terminals show letter
pairs or a plain black flag instead. Match cards pin flags to the outer edges so
the score column stays aligned regardless.

## Development

```sh
go test ./...     # unit tests (HTTP layer via httptest; logic via recorded fixtures)
go vet ./...
go run ./cmd/demo -print   # render one dashboard frame from static data
```

Tests run against recorded JSON fixtures in `internal/sofascore/testdata/`
captured from the real API — the TLS impersonation itself is only verifiable
against the live service.

## Layout

```
main.go                     # flag parsing, program startup
internal/
  sofascore/                # API client: TLS impersonation, error mapping,
                            #   backoff, pagination; typed endpoints
  domain/                   # event -> Match mapping, live clock, incident filtering
  flags/                    # country code -> emoji flag (+ GB-nation cases)
  ui/                        # Bubble Tea model, dashboard rendering, polling
cmd/
  spike/                    # one-shot API reachability check + fixture capture
  demo/                     # renders the dashboard on static data
```

## Out of scope

Match drill-down views, other tournaments/sports, notifications, persistence,
and historical stats. See `docs/PLAN.md` for the full design.
