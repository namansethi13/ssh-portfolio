# CLAUDE.md

A personal portfolio served as a terminal UI over SSH: visitors run `ssh` against the server and get a Bubble Tea app instead of a shell. Written in Go with the Charm stack (Wish, Bubble Tea, Lip Gloss).

## Commands

```sh
go run .                    # start the server on :2223 (run from the repo root, see Host key)
ssh -p 2223 localhost       # connect to it from another terminal
go build ./... && go vet ./... && go test ./...
gofmt -l .                  # should print nothing
```

Set `PORTFOLIO_API_URL` to use another backend (default `http://localhost:8000/api`) and `PORTFOLIO_ADDR` to listen elsewhere (default `:2223`).

In production it runs as the systemd service `ssh-portfolio` on port 22, from `~/.local/bin/ssh-portfolio`. The VM's own sshd is on port 2222. To deploy: `go build -o ~/.local/bin/ssh-portfolio . && sudo systemctl restart ssh-portfolio`.

Check UI changes by connecting over SSH from a real terminal; with piped input the window size is 0x0 and the UI renders blank.

## Architecture

- `main.go`: calls `server.Start()`.
- `server/server.go`: Wish SSH server. Its Bubble Tea middleware creates a new `portfolio.Model` per session, so visitors don't share state. No auth is configured.
- `api/`: HTTP client for the backend.
- `portfolio/`: the UI, with no knowledge of SSH.
  - `model.go`: navigation and rendering. `Model` holds the `tab`s of the top navigation; each has a stack of `page`s, the last of which is on screen (a blog post opens on top of the post list). A page shows either a list of items to open or scrollable text, and loads its content on the first visit.
  - `pages.go`: the tabs and what each section loads and shows. Add new sections here. Also `shortLink`, for URLs too long for one line: the website redirects `/go/...` to `core/short_links.py` in the backend.
  - `html.go`: flattens the HTML in blog posts to text.
  - `links.go`: clickable links (OSC 8). Pass free text from the API through `linkify`.
  - `styles.go`: Lip Gloss styles. `colors.go`: the palette.

## Content

No portfolio content lives in this repo. It comes from the Django project `blog-backend` (`~/code/blog-backend` on this machine), is edited in its admin, and is shared with the website (`namansethi13/portfolio` on GitHub). Endpoints: `profile/`, `technologies/`, `experience/`, `projects/`, `education/`, `blog/`, `blog/<slug>/`.

Keep the UI very simple: plain text, few keys, minimal styling.

## Gotchas

- **Charm v2 imports:** use the `charm.land/...` paths (`charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/wish/v2`, `charm.land/ssh`), not `github.com/charmbracelet/...`. Most online examples are v1. In v2, `View()` returns `tea.View` (via `tea.NewView`) and key presses are `tea.KeyPressMsg`.
- **Ctrl+C is an ordinary key press** in Bubble Tea v2, so `Model` has to handle it to quit.
- **Links must be visible and fit on one line** (74 columns in an 80-column window). The macOS Terminal ignores OSC 8 links and only opens URLs it can see on a single line.
- **No underline colors:** don't use Lip Gloss's `UnderlineColor`. The macOS Terminal misreads it as blinking text.
- **Host key:** no key is configured, so Wish loads `id_ed25519` from the working directory and generates one if it is missing. Running from another directory therefore changes the server's identity and triggers host key warnings for clients.
- **`id_ed25519` is a private key.** It is gitignored; never print or commit it.
- **`go.mod`** marks every dependency `// indirect`, including the direct ones; `go mod tidy` fixes this.
