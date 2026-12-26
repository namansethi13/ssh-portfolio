package server

import (
	"cmp"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"

	"ssh-portfolio/api"
	"ssh-portfolio/portfolio"
)

const (
	defaultAddr   = ":2223"
	defaultAPIURL = "http://localhost:8000/api"
)

func Start() error {
	addr := cmp.Or(os.Getenv("PORTFOLIO_ADDR"), defaultAddr)
	apiURL := cmp.Or(os.Getenv("PORTFOLIO_API_URL"), defaultAPIURL)
	client := api.NewClient(apiURL)

	server, err := wish.NewServer(
		wish.WithAddress(addr),

		wish.WithMiddleware(
			bubbletea.Middleware(
				func(_ ssh.Session) (tea.Model, []tea.ProgramOption) {
					// Without this, a session would catch the signal that stops the server.
					return portfolio.NewModel(client), []tea.ProgramOption{tea.WithoutSignalHandler()}
				},
			),
		),
	)

	if err != nil {
		return err
	}

	log.Printf("SSH server listening on %s, using API %s", addr, apiURL)

	return server.ListenAndServe()
}
