package sofascore

// The structs below mirror the subset of the Sofascore API responses the TUI
// needs. Unused fields (translations, colors, venue extras, …) are omitted —
// encoding/json silently ignores them.

// Season is one entry from /unique-tournament/{id}/seasons.
type Season struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Year string `json:"year"`
}

// Country carries the ISO codes used to derive an emoji flag.
type Country struct {
	Alpha2 string `json:"alpha2"`
	Alpha3 string `json:"alpha3"`
	Name   string `json:"name"`
}

// Team is a competitor (a national team for the World Cup).
type Team struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	ShortName string  `json:"shortName"`
	NameCode  string  `json:"nameCode"`
	National  bool    `json:"national"`
	Country   Country `json:"country"`
}

// Score holds the running and per-period scores for one side.
type Score struct {
	Current int `json:"current"`
	Display int `json:"display"`
	Period1 int `json:"period1"`
	Period2 int `json:"period2"`
}

// Status is the match state. Type is one of notstarted/inprogress/finished;
// Description carries human labels like "Halftime", "Ended", "AET".
type Status struct {
	Code        int    `json:"code"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// EventTime carries the live-clock anchors. CurrentPeriodStartTimestamp is the
// unix time the current period kicked off, used to compute the live minute.
type EventTime struct {
	PeriodLength                int   `json:"periodLength"`
	OvertimeLength              int   `json:"overtimeLength"`
	TotalPeriodCount            int   `json:"totalPeriodCount"`
	CurrentPeriodStartTimestamp int64 `json:"currentPeriodStartTimestamp"`
}

// RoundInfo names the stage. Round is the numeric round; Name is set for
// knockout rounds ("Round of 16", "Quarterfinal", …).
type RoundInfo struct {
	Round int    `json:"round"`
	Name  string `json:"name"`
}

// UniqueTournament identifies the competition; ID 16 is the FIFA World Cup.
type UniqueTournament struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Tournament is the per-event tournament wrapper. GroupName ("Group A") and
// the nested UniqueTournament come from here.
type Tournament struct {
	ID               int              `json:"id"`
	Name             string           `json:"name"`
	GroupName        string           `json:"groupName"`
	UniqueTournament UniqueTournament `json:"uniqueTournament"`
}

// Event is a single match from the schedule or live feeds.
type Event struct {
	ID             int        `json:"id"`
	Slug           string     `json:"slug"`
	StartTimestamp int64      `json:"startTimestamp"`
	Tournament     Tournament `json:"tournament"`
	Season         Season     `json:"season"`
	RoundInfo      RoundInfo  `json:"roundInfo"`
	Status         Status     `json:"status"`
	HomeTeam       Team       `json:"homeTeam"`
	AwayTeam       Team       `json:"awayTeam"`
	HomeScore      Score      `json:"homeScore"`
	AwayScore      Score      `json:"awayScore"`
	Time           EventTime  `json:"time"`
	WinnerCode     int        `json:"winnerCode"`
}

// Player is the minimal player shape used by incidents.
type Player struct {
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
}

// Incident is one timeline entry from /event/{id}/incidents. IncidentType is
// "goal", "card", "period", "substitution", … and IncidentClass refines it
// ("yellow"/"red" for cards, "regular"/"penalty"/"ownGoal" for goals).
type Incident struct {
	IncidentType  string `json:"incidentType"`
	IncidentClass string `json:"incidentClass"`
	Time          int    `json:"time"`
	AddedTime     int    `json:"addedTime"`
	IsHome        bool   `json:"isHome"`
	HomeScore     int    `json:"homeScore"`
	AwayScore     int    `json:"awayScore"`
	Text          string `json:"text"`
	Rescinded     bool   `json:"rescinded"`
	Player        Player `json:"player"`
	Assist1       Player `json:"assist1"`
}

// --- Raw envelope types for the list endpoints. ---

type seasonsResponse struct {
	Seasons []Season `json:"seasons"`
}

type eventsResponse struct {
	Events      []Event `json:"events"`
	HasNextPage bool    `json:"hasNextPage"`
}

type incidentsResponse struct {
	Incidents []Incident `json:"incidents"`
}
