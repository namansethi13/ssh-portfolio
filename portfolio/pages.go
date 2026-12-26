package portfolio

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"ssh-portfolio/api"
)

// siteURL is the website version of this portfolio. Its /go/ addresses are short
// links that redirect to the real, long ones: see shortLink.
const siteURL = "https://namansethi.is-a.dev"

// sections returns the pages in the top navigation, in order.
func sections(client *api.Client) []*page {
	section := func(title string, load func(*api.Client) (content, error)) *page {
		return &page{title: title, load: func() (content, error) { return load(client) }}
	}

	return []*page{
		section("About Me", loadAbout),
		section("Experience", loadExperience),
		section("Projects", loadProjects),
		section("Education", loadEducation),
		section("Blog", loadBlog),
	}
}

func loadAbout(client *api.Client) (content, error) {
	profile, err := client.Profile()
	if err != nil {
		return content{}, err
	}
	techs, err := client.Technologies()
	if err != nil {
		return content{}, err
	}

	var names []string
	for _, t := range techs {
		names = append(names, t.Name)
	}

	var resume string
	if profile.ResumeURL != "" {
		resume = link("Resume", shortLink("resume"))
	}

	return textContent([]string{
		block(headingStyle.Render(profile.Name), linkify(profile.Tagline)),
		block(headingStyle.Render("Technologies"), strings.Join(names, ", ")),
		block(
			headingStyle.Render("Links"),
			link("Email", prefixed("mailto:", profile.Email)),
			link("LinkedIn", profile.LinkedinURL),
			link("GitHub", profile.GithubURL),
			link("Twitter", profile.TwitterURL),
			resume,
		),
	}), nil
}

func loadExperience(client *api.Client) (content, error) {
	experience, err := client.Experience()
	if err != nil {
		return content{}, err
	}

	var blocks []string
	for _, e := range experience {
		lines := []string{
			headingStyle.Render(e.Role + " @ " + e.Company),
			e.Period,
		}
		for _, d := range e.Description {
			lines = append(lines, "- "+linkify(d))
		}
		blocks = append(blocks, block(lines...))
	}
	return textContent(blocks), nil
}

func loadProjects(client *api.Client) (content, error) {
	projects, err := client.Projects()
	if err != nil {
		return content{}, err
	}

	var blocks []string
	for _, p := range projects {
		blocks = append(blocks, block(
			headingStyle.Render(p.Name),
			strings.Join(p.TechStack, ", "),
			linkify(p.Description),
			link("Link", p.Link),
			link("GitHub", p.GithubURL),
		))
	}
	return textContent(blocks), nil
}

func loadEducation(client *api.Client) (content, error) {
	education, err := client.Education()
	if err != nil {
		return content{}, err
	}

	var blocks []string
	for _, e := range education {
		blocks = append(blocks, block(
			headingStyle.Render(e.Degree),
			e.Period,
			e.Institution,
			prefixed("CGPA: ", e.CGPA),
		))
	}
	return textContent(blocks), nil
}

func loadBlog(client *api.Client) (content, error) {
	posts, err := client.Posts()
	if err != nil {
		return content{}, err
	}

	var items []item
	for _, post := range posts {
		items = append(items, item{label: post.Title, open: func() *page {
			return &page{title: post.Title, load: func() (content, error) {
				return loadPost(client, post.Slug)
			}}
		}})
	}
	return content{items: items}, nil
}

func loadPost(client *api.Client, slug string) (content, error) {
	post, err := client.Post(slug)
	if err != nil {
		return content{}, err
	}

	slices.SortStableFunc(post.Sections, func(a, b api.Section) int {
		return cmp.Compare(a.Order, b.Order)
	})

	blocks := []string{block(titleStyle.Render(post.Title), post.Date)}
	for _, s := range post.Sections {
		body := htmlToText(s.Content)
		if s.Type == "image" {
			body = imageText(s)
		}
		var heading string
		if s.Title != "" {
			heading = headingStyle.Render(s.Title)
		}
		blocks = append(blocks, block(heading, body))
	}
	blocks = append(blocks, link("Read on the web", shortLink("post/%d", post.ID)))
	return textContent(blocks), nil
}

// imageText describes an image, which the terminal can't show, and links to it.
func imageText(s api.Section) string {
	var open string
	if s.Image != "" {
		open = link("Open image", shortLink("image/%d", s.ID))
	}
	return block("[image: "+cmp.Or(s.AltText, "no description")+"]", open)
}

// textContent separates blocks with blank lines and wraps them to the page.
func textContent(blocks []string) content {
	blocks = slices.DeleteFunc(blocks, func(b string) bool { return b == "" })
	if len(blocks) == 0 {
		return content{}
	}
	text := strings.Join(blocks, "\n\n")
	return content{text: func(width int) string {
		return strings.ReplaceAll(lipgloss.Wrap(text, width, ""), urlHyphen, "-")
	}}
}

// block joins the non-empty lines.
func block(lines ...string) string {
	return strings.Join(slices.DeleteFunc(lines, func(l string) bool { return l == "" }), "\n")
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

// shortLink returns an address on the website that redirects to a longer one.
// The backend (core/short_links.py) resolves it.
func shortLink(format string, args ...any) string {
	return siteURL + "/go/" + fmt.Sprintf(format, args...)
}

// link renders a labelled, clickable URL, or nothing if url is empty.
func link(label, url string) string {
	if url == "" {
		return ""
	}
	return label + ": " + hyperlink(url, "")
}
