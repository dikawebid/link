package main

import (
	"net/url"
	"path"
	"regexp"
	"strings"
)

// Media is a screenshot or video found in the repo's README.
type Media struct {
	Kind string `json:"kind"` // image | video | youtube
	URL  string `json:"url"`
	Alt  string `json:"alt,omitempty"`
}

const maxMedia = 10

var (
	mdImageRe   = regexp.MustCompile(`!\[([^\]]*)\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)
	htmlTagRe   = regexp.MustCompile(`(?is)<(img|video|source)\b[^>]*>`)
	attrRe      = regexp.MustCompile(`(?is)\b([a-z][a-z0-9:-]*)\s*=\s*("([^"]*)"|'([^']*)')`)
	pictureRe   = regexp.MustCompile(`(?is)<picture\b.*?</picture>`)
	attachRe    = regexp.MustCompile(`https://github\.com/user-attachments/assets/[0-9a-fA-F-]{20,}`)
	youtubeRe   = regexp.MustCompile(`https?://(?:www\.)?(?:youtube\.com/watch\?v=|youtu\.be/|youtube\.com/embed/)([A-Za-z0-9_-]{11})`)
	videoExtRe  = regexp.MustCompile(`(?i)\.(mp4|webm|mov)(\?|#|$)`)
	imageExtRe  = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp|avif)(\?|#|$)`)
	badgeHostRe = regexp.MustCompile(`(?i)(shields\.io|badgen\.net|badge\.fury\.io|travis-ci|circleci|codecov\.io|coveralls\.io|app\.netlify|deepscan|sonarcloud|goreportcard|pkg\.go\.dev/badge|readthedocs\.org/projects/.*/badge|star-history\.com|api\.star-history|contrib\.rocks|opencollective\.com|buymeacoffee|ko-fi\.com|liberapay|paypal|discord(app)?\.com/api|img\.youtube\.com|/actions/workflows/|/workflows/.*/badge|badge)`)
)

func attrs(tag string) map[string]string {
	m := map[string]string{}
	for _, a := range attrRe.FindAllStringSubmatch(tag, -1) {
		v := a[3]
		if v == "" {
			v = a[4]
		}
		m[strings.ToLower(a[1])] = v
	}
	return m
}

// resolveMediaURL turns README-relative paths into raw.githubusercontent.com
// URLs and GitHub blob links into raw links. Returns "" for anything that is
// not http(s) after resolving.
func resolveMediaURL(owner, repo, ref, src string) string {
	src = strings.TrimSpace(src)
	if src == "" || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "#") {
		return ""
	}
	if strings.HasPrefix(src, "//") {
		src = "https:" + src
	}
	if !strings.Contains(src, "://") {
		p := strings.SplitN(src, "#", 2)[0]
		p = strings.SplitN(p, "?", 2)[0]
		// "javascript:x" or "mailto:x" have no "://" but are not paths.
		if strings.Contains(p, ":") || strings.HasPrefix(strings.TrimPrefix(p, "./"), "../") {
			return ""
		}
		clean := path.Clean("/" + p)
		return "https://raw.githubusercontent.com/" + owner + "/" + repo + "/" + ref + clean
	}
	u, err := url.Parse(src)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	u.Scheme = "https"
	u.Fragment = ""
	if strings.EqualFold(u.Host, "github.com") {
		// github.com/o/r/blob/ref/path(?raw=true) and /raw/ -> raw.githubusercontent.com/o/r/ref/path
		parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 5)
		if len(parts) == 5 && (parts[2] == "blob" || parts[2] == "raw") {
			return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3] + "/" + parts[4]
		}
	}
	return u.String()
}

func isBadgeOrIcon(u, alt, width string) bool {
	if badgeHostRe.MatchString(u) || strings.Contains(strings.ToLower(alt), "badge") {
		return true
	}
	clean := strings.ToLower(strings.SplitN(u, "?", 2)[0])
	if strings.HasSuffix(clean, ".svg") {
		return true // logos and diagrams, rarely screenshots
	}
	base := clean[strings.LastIndex(clean, "/")+1:]
	if strings.Contains(base, "logo") || strings.Contains(base, "icon") || strings.Contains(base, "avatar") || strings.Contains(strings.ToLower(alt), "logo") {
		return true
	}
	if width != "" {
		w := 0
		for _, c := range width {
			if c < '0' || c > '9' {
				break
			}
			w = w*10 + int(c-'0')
		}
		if w > 0 && w < 120 {
			return true
		}
	}
	return false
}

// ExtractMedia finds screenshots and videos in a GitHub README.
func ExtractMedia(owner, repo, readme string) []Media {
	return ExtractMediaWith(readme, func(src string) string { return resolveMediaURL(owner, repo, "HEAD", src) })
}

// resolveAgainst resolves paths in a README or page against base (the
// README's raw URL or the page URL); GitHub blob links still become raw links.
func resolveAgainst(base string) func(string) string {
	b, err := url.Parse(base)
	return func(src string) string {
		src = strings.TrimSpace(src)
		if strings.Contains(src, "://") || strings.HasPrefix(src, "//") {
			return resolveMediaURL("", "", "", src)
		}
		if err != nil || src == "" || strings.HasPrefix(src, "#") || strings.HasPrefix(src, "data:") {
			return ""
		}
		if p := strings.SplitN(src, "?", 2)[0]; strings.Contains(p, ":") {
			return ""
		}
		ref, perr := url.Parse(src)
		if perr != nil {
			return ""
		}
		return safeLink(b.ResolveReference(ref).String())
	}
}

// ExtractMediaWith finds screenshots and videos in README or page text, in
// reading order, resolving relative paths with resolve. For <picture>
// blocks only the light-mode <img> is kept, so the gallery doesn't show
// each screenshot twice.
func ExtractMediaWith(readme string, resolve func(string) string) []Media {
	var out []Media
	seen := map[string]bool{}
	add := func(m Media) {
		if m.URL == "" || seen[m.URL] || len(out) >= maxMedia {
			return
		}
		seen[m.URL] = true
		out = append(out, m)
	}

	// Drop <source> tags inside <picture>, keep the <img> fallback.
	text := pictureRe.ReplaceAllStringFunc(readme, func(p string) string {
		return regexp.MustCompile(`(?is)<source\b[^>]*>`).ReplaceAllString(p, "")
	})

	type hit struct {
		pos int
		m   Media
	}
	var hits []hit
	for _, loc := range mdImageRe.FindAllStringSubmatchIndex(text, -1) {
		alt, src := text[loc[2]:loc[3]], text[loc[4]:loc[5]]
		u := resolve(src)
		if u == "" || isBadgeOrIcon(u, alt, "") || strings.Contains(src, "gh-dark-mode-only") {
			continue
		}
		kind := "image"
		if videoExtRe.MatchString(u) {
			kind = "video"
		}
		hits = append(hits, hit{loc[0], Media{Kind: kind, URL: u, Alt: oneLine(alt)}})
	}
	for _, loc := range htmlTagRe.FindAllStringSubmatchIndex(text, -1) {
		tag := strings.ToLower(text[loc[2]:loc[3]])
		a := attrs(text[loc[0]:loc[1]])
		src := a["src"]
		if src == "" || strings.Contains(src, "gh-dark-mode-only") {
			continue
		}
		u := resolve(src)
		if u == "" {
			continue
		}
		width := ""
		if m := regexp.MustCompile(`(?i)\bwidth\s*=\s*["']?(\d+)`).FindStringSubmatch(text[loc[0]:loc[1]]); m != nil {
			width = m[1]
		}
		kind := "image"
		if tag == "video" || tag == "source" || videoExtRe.MatchString(u) || attachRe.MatchString(u) && tag != "img" {
			kind = "video"
		}
		if kind == "image" && isBadgeOrIcon(u, a["alt"], width) {
			continue
		}
		hits = append(hits, hit{loc[0], Media{Kind: kind, URL: u, Alt: oneLine(a["alt"])}})
	}
	// Bare user-attachments links on their own line are how GitHub embeds uploaded videos.
	for _, loc := range attachRe.FindAllStringIndex(text, -1) {
		lineStart := strings.LastIndex(text[:loc[0]], "\n") + 1
		lineEnd := strings.Index(text[loc[1]:], "\n")
		if lineEnd < 0 {
			lineEnd = len(text) - loc[1]
		}
		line := strings.TrimSpace(text[lineStart : loc[1]+lineEnd])
		if line == text[loc[0]:loc[1]] {
			hits = append(hits, hit{loc[0], Media{Kind: "video", URL: line}})
		}
	}
	for _, loc := range youtubeRe.FindAllStringSubmatchIndex(text, -1) {
		hits = append(hits, hit{loc[0], Media{Kind: "youtube", URL: "https://www.youtube-nocookie.com/embed/" + text[loc[2]:loc[3]]}})
	}

	// reading order
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].pos < hits[j-1].pos; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	for _, h := range hits {
		if h.m.Kind == "image" && !imageExtRe.MatchString(h.m.URL) && !attachRe.MatchString(h.m.URL) && !strings.Contains(h.m.URL, "githubusercontent.com") {
			// Unknown hosts without an image extension are often dynamic badges.
			continue
		}
		add(h.m)
	}
	return out
}
