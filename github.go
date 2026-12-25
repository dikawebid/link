package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// RepoInfo holds facts read from GitHub. These are shown as-is on the
// page ("Fakta cepat"), so the AI cannot change stars, license, etc.
type RepoInfo struct {
	Owner           string    `json:"owner"`
	Name            string    `json:"name"`
	FullName        string    `json:"full_name"`
	HTMLURL         string    `json:"html_url"`
	Description     string    `json:"description"`
	Homepage        string    `json:"homepage"`
	Language        string    `json:"language"`
	License         string    `json:"license"`
	Topics          []string  `json:"topics"`
	Stars           int       `json:"stars"`
	Forks           int       `json:"forks"`
	OpenIssues      int       `json:"open_issues"`
	CreatedAt       time.Time `json:"created_at"`
	PushedAt        time.Time `json:"pushed_at"`
	LatestRelease   string    `json:"latest_release"`
	LatestReleaseAt time.Time `json:"latest_release_at"`
	Archived        bool      `json:"archived"`
	ReadmeURL       string    `json:"readme_url"`
	MetaAvailable   bool      `json:"meta_available"` // false when the GitHub API could not be reached
	Source          string    `json:"source"`         // github | gitlab | gitea | web
	Host            string    `json:"host"`
	Title           string    `json:"title,omitempty"`        // web pages: <title> or og:title
	ContentHash     string    `json:"content_hash,omitempty"` // web pages: hash of the page text
	WebMedia        []Media   `json:"-"`
	CheckedAt       time.Time `json:"checked_at"`
}

type GitHub struct {
	APIBase string // https://api.github.com
	RawBase string // https://raw.githubusercontent.com
	Token   string // optional, raises the rate limit from 60 to 5000 req/hour
	Client  *http.Client
	// Web fetches GitLab, Gitea and other pages (blocks private addresses).
	Web *http.Client
	// HostBase overrides https://<host> for tests.
	HostBase map[string]string
}

var ownerRepoRe = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
var repoNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

// ParseRepoURL accepts https://github.com/owner/repo (with or without
// .git, extra path, query), github.com/owner/repo, git@github.com:owner/repo.git
// and the owner/repo shorthand.
func ParseRepoURL(in string) (owner, repo string, err error) {
	s := strings.TrimSpace(in)
	if s == "" {
		return "", "", errors.New("link repo masih kosong")
	}
	if strings.HasPrefix(s, "git@github.com:") {
		s = "https://github.com/" + strings.TrimPrefix(s, "git@github.com:")
	}
	if !strings.Contains(s, "://") {
		if strings.HasPrefix(strings.ToLower(s), "github.com/") || strings.HasPrefix(strings.ToLower(s), "www.github.com/") {
			s = "https://" + s
		} else {
			s = "https://github.com/" + s
		}
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", "", errors.New("link tidak bisa dibaca")
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	if host != "github.com" {
		return "", "", fmt.Errorf("untuk sekarang baru GitHub yang didukung (dapat: %s)", u.Host)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return "", "", errors.New("link harus berbentuk github.com/pemilik/nama-repo")
	}
	owner, repo = parts[0], strings.TrimSuffix(parts[1], ".git")
	if !ownerRepoRe.MatchString(owner) || !repoNameRe.MatchString(repo) || repo == "." || repo == ".." {
		return "", "", errors.New("nama pemilik atau repo tidak valid")
	}
	return owner, repo, nil
}

func (g *GitHub) get(ctx context.Context, u, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "repo-review")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if g.Token != "" && strings.HasPrefix(u, g.APIBase) {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	return g.Client.Do(req)
}

type apiRepo struct {
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	HTMLURL     string    `json:"html_url"`
	Description string    `json:"description"`
	Homepage    string    `json:"homepage"`
	Language    string    `json:"language"`
	Topics      []string  `json:"topics"`
	Stars       int       `json:"stargazers_count"`
	Forks       int       `json:"forks_count"`
	OpenIssues  int       `json:"open_issues_count"`
	CreatedAt   time.Time `json:"created_at"`
	PushedAt    time.Time `json:"pushed_at"`
	Archived    bool      `json:"archived"`
	Owner       struct {
		Login string `json:"login"`
	} `json:"owner"`
	License *struct {
		SPDX string `json:"spdx_id"`
		Name string `json:"name"`
	} `json:"license"`
}

// ErrRepoNotFound means GitHub answered 404: the repo is gone, renamed
// without a redirect, or private.
var ErrRepoNotFound = errors.New("repo tidak ditemukan atau bersifat privat")

// FetchMeta reads only the GitHub API metadata (no README), for the daily refresh.
func (g *GitHub) FetchMeta(ctx context.Context, owner, repo string) (RepoInfo, error) {
	info := RepoInfo{Owner: owner, Name: repo, FullName: owner + "/" + repo,
		HTMLURL: "https://github.com/" + owner + "/" + repo, CheckedAt: time.Now().UTC()}
	resp, err := g.get(ctx, fmt.Sprintf("%s/repos/%s/%s", g.APIBase, owner, repo), "application/vnd.github+json")
	if err != nil {
		return info, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return info, ErrRepoNotFound
	case resp.StatusCode/100 != 2:
		return info, fmt.Errorf("GitHub API HTTP %d", resp.StatusCode)
	}
	var a apiRepo
	if err := json.Unmarshal(body, &a); err != nil {
		return info, err
	}
	info.Owner, info.Name, info.FullName = a.Owner.Login, a.Name, a.FullName
	info.HTMLURL, info.Description, info.Homepage = a.HTMLURL, a.Description, a.Homepage
	info.Language, info.Topics, info.Archived = a.Language, a.Topics, a.Archived
	info.Stars, info.Forks, info.OpenIssues = a.Stars, a.Forks, a.OpenIssues
	info.CreatedAt, info.PushedAt = a.CreatedAt, a.PushedAt
	if a.License != nil && a.License.SPDX != "" && a.License.SPDX != "NOASSERTION" {
		info.License = a.License.SPDX
	} else if a.License != nil {
		info.License = a.License.Name
	}
	info.MetaAvailable = true

	r, err := g.get(ctx, fmt.Sprintf("%s/repos/%s/releases/latest", g.APIBase, info.FullName), "application/vnd.github+json")
	if err != nil {
		return info, err
	}
	defer r.Body.Close()
	switch {
	case r.StatusCode == 200:
		var rel struct {
			Tag         string    `json:"tag_name"`
			PublishedAt time.Time `json:"published_at"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&rel)
		info.LatestRelease, info.LatestReleaseAt = rel.Tag, rel.PublishedAt
	case r.StatusCode == http.StatusNotFound:
		// no release yet
	default:
		// Don't report "no release" when we simply couldn't tell.
		return info, fmt.Errorf("GitHub API rilis HTTP %d", r.StatusCode)
	}
	return info, nil
}

// Fetch reads repo metadata and README. If the API is unreachable or
// rate-limited it still works from the README alone, so a review can be
// made without a token; the page then says the numbers were not checked.
func (g *GitHub) Fetch(ctx context.Context, owner, repo string) (RepoInfo, string, error) {
	info, metaErr := g.FetchMeta(ctx, owner, repo)
	if errors.Is(metaErr, ErrRepoNotFound) {
		return info, "", fmt.Errorf("repo %s tidak ditemukan atau bersifat privat", info.FullName)
	}
	if metaErr != nil && info.MetaAvailable {
		metaErr = nil // only the release lookup failed; keep the rest
	}
	readme, readmeURL, rerr := g.readme(ctx, info)
	if rerr != nil {
		if metaErr != nil {
			return info, "", fmt.Errorf("gagal membaca repo: %v; README: %v", metaErr, rerr)
		}
		readme = "(README tidak ditemukan)"
	}
	info.ReadmeURL = readmeURL
	return info, readme, nil
}

const maxReadme = 24000

func (g *GitHub) readme(ctx context.Context, info RepoInfo) (string, string, error) {
	// 1) API /readme in raw form (finds README.rst, docs/README.md, etc.)
	if info.MetaAvailable {
		r, err := g.get(ctx, fmt.Sprintf("%s/repos/%s/readme", g.APIBase, info.FullName), "application/vnd.github.raw+json")
		if err == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			r.Body.Close()
			if r.StatusCode == 200 && len(b) > 0 {
				return truncate(string(b)), info.HTMLURL + "#readme", nil
			}
		}
	}
	// 2) raw.githubusercontent.com on the default branch (HEAD)
	for _, name := range []string{"README.md", "readme.md", "README.MD", "README", "README.rst", "Readme.md"} {
		u := fmt.Sprintf("%s/%s/HEAD/%s", g.RawBase, info.FullName, name)
		r, err := g.get(ctx, u, "")
		if err != nil {
			return "", "", err
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		r.Body.Close()
		if r.StatusCode == 200 && len(b) > 0 {
			return truncate(string(b)), fmt.Sprintf("%s/blob/HEAD/%s", info.HTMLURL, name), nil
		}
	}
	return "", "", errors.New("README tidak ditemukan")
}

func truncate(s string) string {
	if len(s) <= maxReadme {
		return s
	}
	return s[:maxReadme] + "\n\n[README dipotong]"
}

func itoa(i int) string { return strconv.Itoa(i) }
