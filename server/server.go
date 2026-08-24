package server

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"

	"ssh-portfolio/portfolio"
)

func Start() error {
	server, err := wish.NewServer(
		wish.WithAddress(":2223"),

		wish.WithMiddleware(
			bubbletea.Middleware(
				func(_ ssh.Session) (tea.Model, []tea.ProgramOption) {
					return portfolio.NewModel(), nil
				},
			),
		),
	)

	if err != nil {
		return err
	}

	log.Println("SSH server listening on :2223")

	return server.ListenAndServe()
}
