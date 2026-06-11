package sofascore

import (
	"errors"
	"fmt"
)

// World Cup identifiers. The uniqueTournament id is stable; the season id is
// resolved at runtime, with this value as the fallback when the seasons call
// is denied.
const (
	WorldCupTournamentID = 16
	FallbackSeasonID     = 58210
)

// Seasons returns all seasons for a tournament, newest first.
func (c *Client) Seasons(tournamentID int) ([]Season, error) {
	var resp seasonsResponse
	path := fmt.Sprintf("/unique-tournament/%d/seasons", tournamentID)
	if err := c.getJSON(path, &resp); err != nil {
		return nil, err
	}
	return resp.Seasons, nil
}

// CurrentSeasonID resolves the latest season for a tournament. If the seasons
// call fails or returns nothing, it falls back to FallbackSeasonID so the
// dashboard can still load.
func (c *Client) CurrentSeasonID(tournamentID int) (int, error) {
	seasons, err := c.Seasons(tournamentID)
	if err != nil {
		return FallbackSeasonID, err
	}
	if len(seasons) == 0 {
		return FallbackSeasonID, nil
	}
	return seasons[0].ID, nil
}

// SeasonEvents fetches every event (past and upcoming) for a tournament
// season. It paginates the "last" and "next" directions until hasNextPage is
// false, then deduplicates by event id (an event can appear in both feeds).
//
// A direction with no events 404s (e.g. "last" before a tournament has played
// any matches); that is treated as an empty direction, not a fatal error.
func (c *Client) SeasonEvents(tournamentID, seasonID int) ([]Event, error) {
	var all []Event
	for _, direction := range []string{"last", "next"} {
		for page := 0; ; page++ {
			if page > 0 {
				c.sleep(c.pageDelay)
			}
			path := fmt.Sprintf("/unique-tournament/%d/season/%d/events/%s/%d",
				tournamentID, seasonID, direction, page)
			var resp eventsResponse
			if err := c.getJSON(path, &resp); err != nil {
				// No events in this direction yet — move on.
				if isNotFound(err) {
					break
				}
				return nil, err
			}
			all = append(all, resp.Events...)
			if !resp.HasNextPage {
				break
			}
		}
	}
	return dedupeEvents(all), nil
}

// isNotFound reports whether err is a Sofascore 404.
func isNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Kind == ErrNotFound
}

// LiveEvents returns the currently in-progress football events for a
// tournament, from the single global live feed.
func (c *Client) LiveEvents(tournamentID int) ([]Event, error) {
	var resp eventsResponse
	if err := c.getJSON("/sport/football/events/live", &resp); err != nil {
		return nil, err
	}
	var out []Event
	for _, e := range resp.Events {
		if e.Tournament.UniqueTournament.ID == tournamentID {
			out = append(out, e)
		}
	}
	return out, nil
}

// Incidents returns the timeline (goals, cards, periods, …) for one event.
func (c *Client) Incidents(eventID int) ([]Incident, error) {
	var resp incidentsResponse
	path := fmt.Sprintf("/event/%d/incidents", eventID)
	if err := c.getJSON(path, &resp); err != nil {
		return nil, err
	}
	return resp.Incidents, nil
}

// dedupeEvents removes duplicate events by id, preserving first-seen order.
func dedupeEvents(events []Event) []Event {
	seen := make(map[int]struct{}, len(events))
	out := make([]Event, 0, len(events))
	for _, e := range events {
		if _, ok := seen[e.ID]; ok {
			continue
		}
		seen[e.ID] = struct{}{}
		out = append(out, e)
	}
	return out
}
