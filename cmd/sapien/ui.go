package main

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/state"
	"github.com/logicalsapien/sapien-cli/internal/statusview"
)

type dashboardModel struct {
	cfg *config.Root
	st  *state.Store
}

type tickMsg struct{}

func (m dashboardModel) Init() tea.Cmd {
	n := m.cfg.UI.StatusIntervalSeconds
	if n <= 0 {
		n = 2
	}
	return tea.Tick(time.Duration(n)*time.Second, func(_ time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		return m, nil
	case tickMsg:
		return m, m.Init()
	}
	return m, nil
}

func (m dashboardModel) View() string {
	r, err := m.st.Load()
	if err != nil {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(err.Error())
	}
	body := statusview.Snapshot(m.cfg, r, time.Now())
	return lipgloss.NewStyle().Padding(1).Render(body + "\nPress q to quit.")
}

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Live dashboard (Bubble Tea) showing providers and cooldown state",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		st := state.NewStore("")
		p := tea.NewProgram(dashboardModel{cfg: cfg, st: st})
		_, err = p.Run()
		return err
	},
}
