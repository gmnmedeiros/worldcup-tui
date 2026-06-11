// Command spike verifies that we can reach the Sofascore API from Go.
// Plain HTTP clients get a 403 (TLS-fingerprint blocking at the CDN), and as
// of 2026-06-11 Chrome TLS impersonation via bogdanfinn/tls-client is no longer
// enough on its own — the request must also carry the header
// `x-requested-with: XMLHttpRequest`, which clears Sofascore's "challenge" 403.
// The spike fetches seasons, one season events page, the live football feed,
// and one match's incidents, saving each raw response as a test fixture.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

const (
	baseURL      = "https://api.sofascore.com/api/v1"
	worldCupID   = 16
	fixtureDir   = "internal/sofascore/testdata"
	requestDelay = 300 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "SPIKE FAILED: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	jar := tls_client.NewCookieJar()
	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(),
		tls_client.WithTimeoutSeconds(30),
		tls_client.WithClientProfile(profiles.Chrome_133),
		tls_client.WithCookieJar(jar),
	)
	if err != nil {
		return fmt.Errorf("create tls client: %w", err)
	}

	if err := os.MkdirAll(fixtureDir, 0o755); err != nil {
		return err
	}

	// 1. Seasons list.
	seasonsBody, err := get(client,
		fmt.Sprintf("%s/unique-tournament/%d/seasons", baseURL, worldCupID))
	if err != nil {
		return err
	}
	if err := save("seasons.json", seasonsBody); err != nil {
		return err
	}

	var seasons struct {
		Seasons []struct {
			Name string `json:"name"`
			Year string `json:"year"`
			ID   int    `json:"id"`
		} `json:"seasons"`
	}
	if err := json.Unmarshal(seasonsBody, &seasons); err != nil {
		return fmt.Errorf("seasons response is not the expected JSON: %w", err)
	}
	if len(seasons.Seasons) == 0 {
		return fmt.Errorf("seasons response contained no seasons")
	}
	fmt.Println("Seasons (newest first):")
	for i, s := range seasons.Seasons {
		if i >= 5 {
			break
		}
		fmt.Printf("  id=%d  %s (%s)\n", s.ID, s.Name, s.Year)
	}
	latest := seasons.Seasons[0]

	time.Sleep(requestDelay)

	// 2. One page of season events (direction "next", page 0).
	eventsBody, err := get(client,
		fmt.Sprintf("%s/unique-tournament/%d/season/%d/events/next/0", baseURL, worldCupID, latest.ID))
	if err != nil {
		// A finished/not-yet-scheduled season can 404 on "next"; try "last".
		fmt.Printf("  'next' page failed (%v), trying 'last'\n", err)
		time.Sleep(requestDelay)
		eventsBody, err = get(client,
			fmt.Sprintf("%s/unique-tournament/%d/season/%d/events/last/0", baseURL, worldCupID, latest.ID))
		if err != nil {
			return err
		}
	}
	if err := save("season_events_page0.json", eventsBody); err != nil {
		return err
	}

	var events struct {
		Events []struct {
			ID        int   `json:"id"`
			StartTime int64 `json:"startTimestamp"`
			HomeTeam  struct {
				Name string `json:"name"`
			} `json:"homeTeam"`
			AwayTeam struct {
				Name string `json:"name"`
			} `json:"awayTeam"`
		} `json:"events"`
		HasNextPage bool `json:"hasNextPage"`
	}
	if err := json.Unmarshal(eventsBody, &events); err != nil {
		return fmt.Errorf("events response is not the expected JSON: %w", err)
	}
	fmt.Printf("\nSeason %d (%s) events page 0: %d events, hasNextPage=%v\n",
		latest.ID, latest.Year, len(events.Events), events.HasNextPage)
	for i, e := range events.Events {
		if i >= 3 {
			break
		}
		fmt.Printf("  %s vs %s  (%s)\n", e.HomeTeam.Name, e.AwayTeam.Name,
			time.Unix(e.StartTime, 0).Local().Format("2006-01-02 15:04"))
	}

	// 3. Live football events (filter to World Cup) + incidents for one live
	//    WC match — fixtures for the domain/UI steps. Best-effort: if nothing
	//    is live, we skip without failing the spike.
	time.Sleep(requestDelay)
	if liveBody, err := get(client, baseURL+"/sport/football/events/live"); err != nil {
		fmt.Printf("  live events fetch failed (%v), skipping live fixtures\n", err)
	} else {
		if err := save("live_events.json", liveBody); err != nil {
			return err
		}
		var live struct {
			Events []struct {
				ID         int `json:"id"`
				Tournament struct {
					UniqueTournament struct {
						ID int `json:"id"`
					} `json:"uniqueTournament"`
				} `json:"tournament"`
			} `json:"events"`
		}
		_ = json.Unmarshal(liveBody, &live)
		var wcLiveID int
		for _, e := range live.Events {
			if e.Tournament.UniqueTournament.ID == worldCupID {
				wcLiveID = e.ID
				break
			}
		}
		fmt.Printf("Live football events: %d total; first World Cup live id=%d\n", len(live.Events), wcLiveID)
		if wcLiveID != 0 {
			time.Sleep(requestDelay)
			if incBody, err := get(client, fmt.Sprintf("%s/event/%d/incidents", baseURL, wcLiveID)); err != nil {
				fmt.Printf("  incidents fetch failed (%v), skipping\n", err)
			} else if err := save("incidents.json", incBody); err != nil {
				return err
			}
		}
	}

	fmt.Println("\nSPIKE OK: Chrome impersonation + x-requested-with returns JSON, no 403.")
	return nil
}

func get(client tls_client.HttpClient, url string) ([]byte, error) {
	req, err := fhttp.NewRequest(fhttp.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header = fhttp.Header{
		"accept":           {"*/*"},
		"accept-language":  {"en-US,en;q=0.9"},
		"origin":           {"https://www.sofascore.com"},
		"referer":          {"https://www.sofascore.com/"},
		"user-agent":       {"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"},
		"x-requested-with": {"XMLHttpRequest"}, // the header that clears Sofascore's "challenge" 403
		fhttp.HeaderOrderKey: {
			"accept", "accept-language", "origin", "referer",
			"user-agent", "x-requested-with",
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("GET %s: read body: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d: %.200s", url, resp.StatusCode, body)
	}
	fmt.Printf("GET %s -> %d (%d bytes)\n", url, resp.StatusCode, len(body))
	return body, nil
}

func save(name string, body []byte) error {
	path := filepath.Join(fixtureDir, name)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return err
	}
	fmt.Printf("  saved %s\n", path)
	return nil
}
