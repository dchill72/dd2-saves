package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dchill72/dd2-saves/internal/steam"
	"github.com/dchill72/dd2-saves/internal/ui"
)

func main() {
	users, err := steam.FindUsers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not find Steam users: %v\n", err)
		os.Exit(1)
	}
	if len(users) == 0 {
		fmt.Fprintln(os.Stderr, "error: no Steam users found under ~/.local/share/Steam/userdata")
		os.Exit(1)
	}

	// When there is exactly one user we can resolve the save path up front.
	// With multiple users the UI will prompt for selection and set it then.
	var savePath string
	if len(users) == 1 {
		savePath, err = steam.SavePath(users[0].ID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: could not determine save path: %v\n", err)
			os.Exit(1)
		}
	}

	m := ui.New(users, savePath)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
