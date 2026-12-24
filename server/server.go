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

const defaultAPIURL = "http://localhost:8000/api"

func Start() error {
	apiURL := cmp.Or(os.Getenv("PORTFOLIO_API_URL"), defaultAPIURL)
	client := api.NewClient(apiURL)

	server, err := wish.NewServer(
		wish.WithAddress(":2223"),

		wish.WithMiddleware(
			bubbletea.Middleware(
				func(_ ssh.Session) (tea.Model, []tea.ProgramOption) {
					return portfolio.NewModel(client), nil
				},
			),
		),
	)

	if err != nil {
		return err
	}

	log.Printf("SSH server listening on :2223, using API %s", apiURL)

	return server.ListenAndServe()
}
