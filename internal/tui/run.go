// Package tui runs the interactive installation manager.
package tui

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/backend"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/charmbracelet/x/term"
)

// Run starts the source TUI with real terminal descriptors. Mutations finish
// or roll back before shutdown, including handled signals and terminal loss.
func Run(root string) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return fmt.Errorf("the TUI requires an interactive terminal; run make run from a terminal")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve source root: %w", err)
	}
	homes, err := install.EnvironmentHomes()
	if err != nil {
		return err
	}
	service, err := install.New(abs, homes)
	if err != nil {
		return err
	}
	tracked := backend.Track(service)
	defer tracked.Close()
	program := tea.NewProgram(app.New(tracked, abs), tea.WithoutSignalHandler())
	signals, done := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	defer close(done)
	go func() {
		for {
			select {
			case <-signals:
				program.Send(app.Shutdown{})
			case <-done:
				return
			}
		}
	}()
	final, err := program.Run()
	if err == nil {
		if m, ok := final.(app.Model); ok && m.QuitAfter && m.Err != "" {
			return fmt.Errorf("%s", m.Err)
		}
	}
	return err
}
