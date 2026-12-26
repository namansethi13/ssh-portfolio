// Package api is a client for the portfolio backend (the blog-backend Django
// project), which also serves the website.
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Profile struct {
	Name        string `json:"name"`
	Tagline     string `json:"tagline"`
	Email       string `json:"email"`
	LinkedinURL string `json:"linkedin_url"`
	GithubURL   string `json:"github_url"`
	TwitterURL  string `json:"twitter_url"`
	ResumeURL   string `json:"resume_url"`
}

type Technology struct {
	Name string `json:"name"`
}

type Experience struct {
	Role        string   `json:"role"`
	Company     string   `json:"company"`
	Period      string   `json:"period"`
	Description []string `json:"description"`
}

type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	TechStack   []string `json:"tech_stack"`
	Link        string   `json:"link"`
	GithubURL   string   `json:"github_url"`
}

type Education struct {
	Degree      string `json:"degree"`
	Institution string `json:"institution"`
	Period      string `json:"period"`
	CGPA        string `json:"cgpa"`
}

type Post struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"created_date"`
	Slug        string `json:"url"`
	// Sections is only filled in by Client.Post. The API doesn't sort it.
	Sections []Section `json:"sections"`
}

type Section struct {
	ID      int    `json:"id"`
	Type    string `json:"section_type"`
	Title   string `json:"section_title"`
	Content string `json:"content"`
	Image   string `json:"image"` // path on the backend, e.g. "/media/x.jpg"
	AltText string `json:"alt_text"`
	Order   int    `json:"order"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient takes the API root, e.g. "http://localhost:8000/api".
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) Profile() (Profile, error)           { return get[Profile](c, "/profile/") }
func (c *Client) Technologies() ([]Technology, error) { return get[[]Technology](c, "/technologies/") }
func (c *Client) Experience() ([]Experience, error)   { return get[[]Experience](c, "/experience/") }
func (c *Client) Projects() ([]Project, error)        { return get[[]Project](c, "/projects/") }
func (c *Client) Education() ([]Education, error)     { return get[[]Education](c, "/education/") }
func (c *Client) Posts() ([]Post, error)              { return get[[]Post](c, "/blog/") }

func (c *Client) Post(slug string) (Post, error) {
	return get[Post](c, "/blog/"+url.PathEscape(slug)+"/")
}

func get[T any](c *Client, path string) (T, error) {
	var out T

	res, err := c.http.Get(c.baseURL + path)
	if err != nil {
		return out, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("GET %s: %s", path, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("GET %s: %w", path, err)
	}
	return out, nil
}
