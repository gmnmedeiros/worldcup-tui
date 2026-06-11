// Command worldcup-tui is a terminal dashboard of live and upcoming FIFA World
// Cup matches, powered by the Sofascore API.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/sofascore"
	"github.com/gmnmedeiros/worldcup-tui/internal/ui"
)

func main() {
	cfg := ui.DefaultConfig()

	season := flag.Int("season", 0,
		"Sofascore season id to use (0 = resolve the current World Cup season at startup)")
	flag.DurationVar(&cfg.ScheduleInterval, "schedule-interval", cfg.ScheduleInterval,
		"how often to refresh the full schedule")
	flag.DurationVar(&cfg.LiveInterval, "live-interval", cfg.LiveInterval,
		"how often to refresh live scores while matches are in progress")
	flag.DurationVar(&cfg.LiveWindow, "live-window", cfg.LiveWindow,
		"start live polling when a kickoff is within this window")
	flag.Parse()

	cfg.SeasonID = *season

	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "worldcup-tui:", err)
		os.Exit(1)
	}
}

func run(cfg ui.Config) error {
	client, err := sofascore.New()
	if err != nil {
		return err
	}

	model := ui.NewApp(client, cfg, ui.WithNow(time.Now), ui.WithLastUpdated(time.Now()))
	_, err = tea.NewProgram(model, tea.WithAltScreen()).Run()
	return err
}
