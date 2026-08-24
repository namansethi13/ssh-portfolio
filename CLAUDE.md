# CLAUDE.md

A personal portfolio served as a terminal UI over SSH: visitors run `ssh` against the server and get a Bubble Tea app instead of a shell. Written in Go with the Charm stack (Wish, Bubble Tea, Lip Gloss).

## Commands

```sh
go run .                    # start the server on :2223 (run from the repo root, see Host key)
ssh -p 2223 localhost       # connect to it from another terminal
go build ./... && go vet ./...
gofmt -l .                  # should print nothing
```

There are no tests yet. Check UI changes by connecting over SSH from a real terminal; with piped input the window size is 0x0 and the UI renders blank.

## Architecture

- `main.go`: calls `server.Start()`.
- `server/server.go`: Wish SSH server. Its Bubble Tea middleware creates a new `portfolio.Model` per session, so visitors don't share state. The address is hardcoded, and no auth is configured.
- `portfolio/`: the UI, with no knowledge of SSH.
  - `model.go`: `Model` and its `Init`/`Update`/`View`. Keys: `j`/`k` move, `q` quits.
  - `styles.go`: Lip Gloss styles. `colors.go`: the palette.

Currently only the navbar exists (About Me, Experience, Projects, Education, Blog). Selecting an item only moves the highlight; there are no section pages.

## Gotchas

- **Charm v2 imports:** use the `charm.land/...` paths (`charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/wish/v2`, `charm.land/ssh`), not `github.com/charmbracelet/...`. Most online examples are v1. In v2, `View()` returns `tea.View` (via `tea.NewView`) and key presses are `tea.KeyPressMsg`.
- **Ctrl+C does nothing** unless `Update` handles it; only `q` ends a session.
- **Host key:** no key is configured, so Wish loads `id_ed25519` from the working directory and generates one if it is missing. Running from another directory therefore changes the server's identity and triggers host key warnings for clients.
- **`id_ed25519` is a private key.** It is gitignored; never print or commit it.
- **`go.mod`** marks every dependency `// indirect`, including the direct ones; `go mod tidy` fixes this.
