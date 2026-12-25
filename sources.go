package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Source is any link a review can be made from. GitHub gets the richest
// facts; GitLab and Gitea/Forgejo hosts (Codeberg) have APIs too; anything
// else is read as a web page.
type Source struct {
	Kind     string // github | gitlab | gitea | web
	Host     string // github.com, gitlab.com, codeberg.org, example.com
	Owner    string // for slugs: repo owner, or the site name for web pages
	Name     string // for slugs: repo name, or the last part of the page path
	Path     string // gitlab: group/sub/project; gitea: owner/repo
	FullName string // github: owner/repo; others: host/path
	URL      string
}

func envHosts(key string, defaults ...string) map[string]bool {
	m := map[string]bool{}
	for _, h := range defaults {
		m[h] = true
	}
	for _, h := range strings.Split(os.Getenv(key), ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			m[h] = true
		}
	}
	return m
}

var (
	gitlabHosts = envHosts("GITLAB_HOSTS", "gitlab.com")
	giteaHosts  = envHosts("GITEA_HOSTS", "codeberg.org", "gitea.com")
)

// ParseSource accepts a GitHub repo (any form ParseRepoURL takes), a GitLab
// or Gitea project link, or any other http(s) web page.
func ParseSource(in string) (Source, error) {
	s := strings.TrimSpace(in)
	if owner, repo, err := ParseRepoURL(s); err == nil {
		return Source{Kind: "github", Host: "github.com", Owner: owner, Name: repo, Path: owner + "/" + repo,
			FullName: owner + "/" + repo, URL: "https://github.com/" + owner + "/" + repo}, nil
	}
	if s == "" {
		return Source{}, errors.New("link masih kosong")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Source{}, errors.New("link tidak valid (harus http atau https)")
	}
	host := strings.ToLower(u.Hostname())
	if err := checkPublicHost(host); err != nil {
		return Source{}, err
	}
	if u.Port() != "" && u.Port() != "443" && u.Port() != "80" {
		return Source{}, errors.New("link dengan port khusus tidak didukung")
	}
	host = strings.TrimPrefix(host, "www.")
	if host == "github.com" {
		return Source{}, errors.New("link GitHub harus berbentuk github.com/pemilik/nama-repo")
	}
	parts := []string{}
	for _, p := range strings.Split(strings.Trim(u.EscapedPath(), "/"), "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if gitlabHosts[host] || giteaHosts[host] {
		// Cut UI sub-pages: gitlab.com/group/proj/-/tree/main, codeberg.org/o/r/src/branch/main
		for i, p := range parts {
			if p == "-" || (giteaHosts[host] && i >= 2) {
				parts = parts[:i]
				break
			}
		}
		if len(parts) >= 2 {
			parts[len(parts)-1] = strings.TrimSuffix(parts[len(parts)-1], ".git")
			path := strings.Join(parts, "/")
			kind := "gitlab"
			if giteaHosts[host] {
				kind = "gitea"
				parts = parts[:2]
				path = strings.Join(parts, "/")
			}
			return Source{Kind: kind, Host: host, Owner: parts[0], Name: parts[len(parts)-1], Path: path,
				FullName: host + "/" + path, URL: "https://" + host + "/" + path}, nil
		}
	}
	// Any other page: keep the path, drop query and fragment (tracking codes).
	clean := "https://" + host
	if len(parts) > 0 {
		clean += "/" + strings.Join(parts, "/")
	}
	name := ""
	if len(parts) > 0 {
		name, _ = url.PathUnescape(parts[len(parts)-1])
		name = strings.TrimSuffix(strings.TrimSuffix(name, ".html"), ".htm")
	}
	site := host
	if labels := strings.Split(host, "."); len(labels) >= 2 {
		site = labels[len(labels)-2]
	}
	if cleanSlug(name) == "" {
		name, site = site, host
	}
	return Source{Kind: "web", Host: host, Owner: site, Name: name, Path: strings.Join(parts, "/"),
		FullName: strings.TrimSuffix(host+"/"+strings.Join(parts, "/"), "/"), URL: clean}, nil
}

// checkPublicHost refuses links to this machine or a private network, so a
// review link can't make the runner read internal services.
func checkPublicHost(host string) error {
	h := strings.TrimSuffix(strings.ToLower(host), ".")
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") || !strings.Contains(h, ".") && net.ParseIP(h) == nil {
		return errors.New("link ke jaringan lokal tidak diizinkan")
	}
	if ip := net.ParseIP(h); ip != nil && !publicIP(ip) {
		return errors.New("link ke alamat IP lokal tidak diizinkan")
	}
	return nil
}

func publicIP(ip net.IP) bool {
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() ||
		(ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1]&0xc0 == 64)) // 100.64/10 carrier NAT
}

// newWebClient fetches outside pages. Without a proxy it also checks the IP
// each connection really goes to (DNS can point a public name at 10.x).
func newWebClient(timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if os.Getenv("HTTPS_PROXY") == "" && os.Getenv("https_proxy") == "" {
		d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, addr string, _ syscall.RawConn) error {
			host, _, _ := net.SplitHostPort(addr)
			if ip := net.ParseIP(host); ip != nil && !publicIP(ip) {
				return fmt.Errorf("alamat %s diblokir", host)
			}
			return nil
		}}
		tr.DialContext = d.DialContext
	}
	return &http.Client{Timeout: timeout, Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("terlalu banyak redirect")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return errors.New("redirect ke skema lain diblokir")
		}
		return checkPublicHost(req.URL.Hostname())
	}}
}

// base returns the API origin for a host; tests point it at a fake server.
func (g *GitHub) base(host string) string {
	if b, ok := g.HostBase[host]; ok {
		return b
	}
	return "https://" + host
}

func (g *GitHub) web() *http.Client {
	if g.Web != nil {
		return g.Web
	}
	return g.Client
}

func (g *GitHub) getJSON(ctx context.Context, u string, v any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "repo-review")
	req.Header.Set("Accept", "application/json")
	resp, err := g.web().Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return resp.StatusCode, fmt.Errorf("HTTP %d dari %s", resp.StatusCode, req.URL.Host)
	}
	return resp.StatusCode, json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(v)
}

func (g *GitHub) getText(ctx context.Context, u string, limit int64) (string, int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; repo-review/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")
	resp, err := g.web().Do(req)
	if err != nil {
		return "", 0, "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, limit))
	return string(b), resp.StatusCode, resp.Request.URL.String(), nil
}

// FetchSource reads facts plus the text the AI reviews (README or page text).
func (g *GitHub) FetchSource(ctx context.Context, src Source) (RepoInfo, string, error) {
	switch src.Kind {
	case "github":
		info, readme, err := g.Fetch(ctx, src.Owner, src.Name)
		info.Source, info.Host = "github", "github.com"
		return info, readme, err
	case "gitlab", "gitea":
		info, branch, err := g.forgeMeta(ctx, src)
		if errors.Is(err, ErrRepoNotFound) {
			return info, "", fmt.Errorf("%s tidak ditemukan atau bersifat privat", src.FullName)
		}
		rawBase := strings.TrimSuffix(info.HTMLURL, "/") + "/-/raw/" + branch + "/"
		if src.Kind == "gitea" {
			rawBase = strings.TrimSuffix(info.HTMLURL, "/") + "/raw/branch/" + branch + "/"
		}
		for _, name := range []string{"README.md", "readme.md", "README", "README.rst", "Readme.md"} {
			text, code, _, rerr := g.getText(ctx, rawBase+name, 1<<20)
			if rerr == nil && code == 200 && text != "" {
				info.ReadmeURL = rawBase + name
				return info, truncate(text), nil
			}
		}
		if err != nil {
			return info, "", err
		}
		return info, "(README tidak ditemukan)", nil
	default:
		info, text, _, err := g.fetchWeb(ctx, src)
		return info, text, err
	}
}

// FetchSourceMeta reads only facts, for the daily refresh. For web pages it
// returns a hash of the page text in ContentHash instead of counts.
func (g *GitHub) FetchSourceMeta(ctx context.Context, src Source) (RepoInfo, error) {
	switch src.Kind {
	case "github":
		info, err := g.FetchMeta(ctx, src.Owner, src.Name)
		info.Source, info.Host = "github", "github.com"
		return info, err
	case "gitlab", "gitea":
		info, _, err := g.forgeMeta(ctx, src)
		return info, err
	default:
		info, _, _, err := g.fetchWeb(ctx, src)
		return info, err
	}
}

func (g *GitHub) forgeMeta(ctx context.Context, src Source) (RepoInfo, string, error) {
	info := RepoInfo{Owner: src.Owner, Name: src.Name, FullName: src.FullName, HTMLURL: src.URL,
		Source: src.Kind, Host: src.Host, CheckedAt: time.Now().UTC()}
	api := g.base(src.Host)
	branch := "HEAD"
	if src.Kind == "gitlab" {
		id := url.PathEscape(src.Path)
		var p struct {
			Name        string    `json:"name"`
			Path        string    `json:"path_with_namespace"`
			WebURL      string    `json:"web_url"`
			Description string    `json:"description"`
			Stars       int       `json:"star_count"`
			Forks       int       `json:"forks_count"`
			OpenIssues  int       `json:"open_issues_count"`
			Topics      []string  `json:"topics"`
			Archived    bool      `json:"archived"`
			Branch      string    `json:"default_branch"`
			CreatedAt   time.Time `json:"created_at"`
			Activity    time.Time `json:"last_activity_at"`
			License     *struct {
				Nickname string `json:"nickname"`
				Name     string `json:"name"`
				Key      string `json:"key"`
			} `json:"license"`
		}
		code, err := g.getJSON(ctx, api+"/api/v4/projects/"+id+"?license=true", &p)
		if code == 404 {
			return info, branch, ErrRepoNotFound
		}
		if err != nil {
			return info, branch, err
		}
		info.FullName, info.HTMLURL = src.Host+"/"+p.Path, p.WebURL
		info.Description, info.Topics, info.Archived = p.Description, p.Topics, p.Archived
		info.Stars, info.Forks, info.OpenIssues = p.Stars, p.Forks, p.OpenIssues
		info.CreatedAt, info.PushedAt = p.CreatedAt, p.Activity
		if p.License != nil {
			info.License = strings.ToUpper(p.License.Key)
			if p.License.Nickname != "" {
				info.License = p.License.Nickname
			}
		}
		if p.Branch != "" {
			branch = p.Branch
		}
		info.MetaAvailable = true
		var langs map[string]float64
		if _, err := g.getJSON(ctx, api+"/api/v4/projects/"+id+"/languages", &langs); err == nil {
			best := 0.0
			for l, pct := range langs {
				if pct > best {
					best, info.Language = pct, l
				}
			}
		}
		var rels []struct {
			Tag string    `json:"tag_name"`
			At  time.Time `json:"released_at"`
		}
		if _, err := g.getJSON(ctx, api+"/api/v4/projects/"+id+"/releases?per_page=1", &rels); err != nil {
			return info, branch, err
		} else if len(rels) > 0 {
			info.LatestRelease, info.LatestReleaseAt = rels[0].Tag, rels[0].At
		}
		return info, branch, nil
	}

	// Gitea / Forgejo (Codeberg)
	var r struct {
		FullName    string    `json:"full_name"`
		HTMLURL     string    `json:"html_url"`
		Description string    `json:"description"`
		Website     string    `json:"website"`
		Language    string    `json:"language"`
		Stars       int       `json:"stars_count"`
		Forks       int       `json:"forks_count"`
		OpenIssues  int       `json:"open_issues_count"`
		Archived    bool      `json:"archived"`
		Branch      string    `json:"default_branch"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Licenses    []string  `json:"licenses"`
	}
	code, err := g.getJSON(ctx, api+"/api/v1/repos/"+src.Path, &r)
	if code == 404 {
		return info, branch, ErrRepoNotFound
	}
	if err != nil {
		return info, branch, err
	}
	info.FullName, info.HTMLURL = src.Host+"/"+r.FullName, r.HTMLURL
	info.Description, info.Homepage, info.Language, info.Archived = r.Description, r.Website, r.Language, r.Archived
	info.Stars, info.Forks, info.OpenIssues = r.Stars, r.Forks, r.OpenIssues
	info.CreatedAt, info.PushedAt = r.CreatedAt, r.UpdatedAt
	info.License = strings.Join(r.Licenses, ", ")
	if r.Branch != "" {
		branch = r.Branch
	}
	info.MetaAvailable = true
	var topics struct {
		Topics []string `json:"topics"`
	}
	if _, err := g.getJSON(ctx, api+"/api/v1/repos/"+src.Path+"/topics", &topics); err == nil {
		info.Topics = topics.Topics
	}
	var rel struct {
		Tag string    `json:"tag_name"`
		At  time.Time `json:"published_at"`
	}
	switch code, err := g.getJSON(ctx, api+"/api/v1/repos/"+src.Path+"/releases/latest", &rel); {
	case err == nil:
		info.LatestRelease, info.LatestReleaseAt = rel.Tag, rel.At
	case code == 404:
	default:
		return info, branch, err
	}
	return info, branch, nil
}

var (
	titleRe     = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	metaRe      = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	linkCanonRe = regexp.MustCompile(`(?is)<link\b[^>]*rel=["']?canonical["']?[^>]*>`)
	dropRe      = regexp.MustCompile(`(?is)<(script|style|noscript|svg|template|nav|footer|form|iframe)\b.*?</(script|style|noscript|svg|template|nav|footer|form|iframe)>|<!--.*?-->`)
	blockRe     = regexp.MustCompile(`(?i)<(/?(p|div|section|article|li|ul|ol|h[1-6]|br|tr|table|pre|blockquote|header|main))\b[^>]*>`)
	tagRe       = regexp.MustCompile(`(?s)<[^>]+>`)
	spaceRe     = regexp.MustCompile(`[ \t\r\f\v]+`)
	blankRe     = regexp.MustCompile(`\n\s*\n+`)
	iframeYTRe  = regexp.MustCompile(`(?is)<iframe\b[^>]*src=["']([^"']*youtube[^"']*)["']`)
)

func metaContent(page, key string) string {
	for _, m := range metaRe.FindAllString(page, -1) {
		a := attrs(m)
		if strings.EqualFold(a["name"], key) || strings.EqualFold(a["property"], key) {
			if c := strings.TrimSpace(a["content"]); c != "" {
				return html.UnescapeString(c)
			}
		}
	}
	return ""
}

// pageText turns HTML into readable text for the AI and for change checks.
func pageText(page string) string {
	s := dropRe.ReplaceAllString(page, " ")
	if i := strings.Index(strings.ToLower(s), "<body"); i >= 0 {
		s = s[i:]
	}
	s = blockRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	s = blankRe.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	return strings.TrimSpace(s)
}

func (g *GitHub) fetchWeb(ctx context.Context, src Source) (RepoInfo, string, []Media, error) {
	info := RepoInfo{Owner: src.Owner, Name: src.Name, FullName: src.FullName, HTMLURL: src.URL,
		Source: "web", Host: src.Host, CheckedAt: time.Now().UTC()}
	page, code, finalURL, err := g.getText(ctx, src.URL, 3<<20)
	if err != nil {
		return info, "", nil, fmt.Errorf("gagal membuka %s: %v", src.URL, err)
	}
	if code == 404 || code == 410 {
		return info, "", nil, ErrRepoNotFound
	}
	if code/100 != 2 {
		return info, "", nil, fmt.Errorf("%s membalas HTTP %d", src.Host, code)
	}
	title := metaContent(page, "og:title")
	if m := titleRe.FindStringSubmatch(page); title == "" && m != nil {
		title = html.UnescapeString(strings.TrimSpace(tagRe.ReplaceAllString(m[1], "")))
	}
	desc := metaContent(page, "og:description")
	if desc == "" {
		desc = metaContent(page, "description")
	}
	text := pageText(page)
	sum := sha256.Sum256([]byte(text))
	info.Title = oneLine(title)
	info.Description = oneLine(desc)
	info.ContentHash = hex.EncodeToString(sum[:8])
	info.ReadmeURL = finalURL

	base, _ := url.Parse(finalURL)
	resolve := func(src string) string {
		ref, err := url.Parse(strings.TrimSpace(src))
		if err != nil || base == nil {
			return ""
		}
		return safeLink(base.ResolveReference(ref).String())
	}
	var media []Media
	if og := metaContent(page, "og:image"); og != "" {
		if u := resolve(og); u != "" {
			media = append(media, Media{Kind: "image", URL: u, Alt: info.Title})
		}
	}
	for _, m := range iframeYTRe.FindAllStringSubmatch(page, -1) {
		if id := youtubeRe.FindStringSubmatch(m[1]); id != nil {
			media = append(media, Media{Kind: "youtube", URL: "https://www.youtube-nocookie.com/embed/" + id[1]})
		}
	}
	for _, m := range ExtractMediaWith(page, resolve) {
		if len(media) >= maxMedia {
			break
		}
		dup := false
		for _, x := range media {
			dup = dup || x.URL == m.URL
		}
		if !dup {
			media = append(media, m)
		}
	}
	info.WebMedia = media

	var b strings.Builder
	if title != "" {
		b.WriteString("Judul halaman: " + info.Title + "\n")
	}
	if desc != "" {
		b.WriteString("Deskripsi halaman: " + info.Description + "\n")
	}
	b.WriteString("\n" + text)
	return info, truncate(b.String()), media, nil
}

func mediaFor(info RepoInfo, readme string) []Media {
	switch info.Source {
	case "web":
		return info.WebMedia
	case "gitlab", "gitea":
		if info.ReadmeURL == "" {
			return nil
		}
		return ExtractMediaWith(readme, resolveAgainst(info.ReadmeURL))
	default:
		return ExtractMedia(info.Owner, info.Name, readme)
	}
}
