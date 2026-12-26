package main

import (
	"os"
	"regexp"
	"strings"
	"time"
)

// Riwayat perubahan: selain fakta penting yang dicatat refresh (rilis,
// lisensi, lonjakan stars), dicatat juga perubahan angka harian (sebagai
// "minor") dan setiap kali review ditulis atau ditulis ulang, lengkap
// dengan bagian review yang berubah.

const (
	maxHistory = 90
	minorDays  = 30 // hari berisi angka harian saja dibuang setelah sekian hari
)

// minorChanges: what changed since the last check but is too small or too
// routine for diffData (stars and forks under the threshold, open issues,
// last push date).
func minorChanges(old, cur RepoData, noted []Change) []Change {
	if !cur.Available || cur.Source == "web" {
		return nil
	}
	has := map[string]bool{}
	for _, c := range noted {
		has[c.Field] = true
	}
	var out []Change
	add := func(field, label, from, to string) {
		out = append(out, Change{Field: field, Label: label, From: from, To: to, Minor: true})
	}
	if !has["stars"] && old.Stars != cur.Stars {
		add("stars", "Stars", fmtNum(old.Stars), fmtNum(cur.Stars))
	}
	if !has["forks"] && old.Forks != cur.Forks {
		add("forks", "Forks", fmtNum(old.Forks), fmtNum(cur.Forks))
	}
	if old.OpenIssues != cur.OpenIssues {
		add("open_issues", "Issue terbuka", fmtNum(old.OpenIssues), fmtNum(cur.OpenIssues))
	}
	if old.PushedAt != cur.PushedAt && cur.PushedAt != "" {
		add("pushed_at", "Push terakhir", orNone(old.PushedAt), cur.PushedAt)
	}
	return out
}

// addHistory puts changes at the top of today's entry (newest first) and trims old
// entries: days with only daily numbers go after minorDays, and the list
// keeps at most maxHistory days.
func addHistory(h []HistItem, now time.Time, changes []Change) []HistItem {
	if len(changes) > 0 {
		today := day(now)
		if len(h) > 0 && h[0].Date == today {
			h[0].Changes = append(append([]Change{}, changes...), h[0].Changes...)
		} else {
			h = append([]HistItem{{Date: today, Changes: changes}}, h...)
		}
	}
	cut := day(now.AddDate(0, 0, -minorDays))
	out := h[:0:0]
	for _, it := range h {
		if it.Date < cut && allMinor(it.Changes) {
			continue
		}
		out = append(out, it)
	}
	if len(out) > maxHistory {
		out = out[:maxHistory]
	}
	return out
}

func allMinor(cs []Change) bool {
	for _, c := range cs {
		if !c.Minor {
			return false
		}
	}
	return true
}

// reviewEvents says what a write of a review means for its history: a first
// write, or a rewrite with the parts that changed. oldMD is nil for a new review.
func reviewEvents(oldMD, newMD []byte, model string) []Change {
	if oldMD == nil {
		return []Change{{Field: "created", Label: "Review ditulis", To: model}}
	}
	ofm, obody := mdParts(string(oldMD))
	nfm, nbody := mdParts(string(newMD))
	var parts []string
	for _, k := range fmKeys {
		if norm(ofm[k.key]) != norm(nfm[k.key]) {
			parts = append(parts, k.label)
		}
	}
	oSec, oOrder := sections(obody)
	nSec, nOrder := sections(nbody)
	for _, name := range nOrder {
		o, had := oSec[name]
		label := name
		if name == "" {
			label = "Pembuka"
		}
		switch {
		case !had:
			parts = append(parts, label+" (baru)")
		case norm(o) != norm(nSec[name]):
			parts = append(parts, label)
		}
	}
	for _, name := range oOrder {
		if _, ok := nSec[name]; !ok {
			label := name
			if name == "" {
				label = "Pembuka"
			}
			parts = append(parts, label+" (dihapus)")
		}
	}
	out := []Change{{Field: "rewrite", Label: "Review ditulis ulang", To: strings.Join(parts, ", ")}}
	if om, nm := unq(ofm["model"]), unq(nfm["model"]); om != nm && nm != "" {
		out = append(out, Change{Field: "model", Label: "Model AI", From: orNone(om), To: nm})
	}
	return out
}

// Front matter keys that are part of the review itself (not repo facts,
// dates or the model) and the name a reader knows them by.
var fmKeys = []struct{ key, label string }{
	{"title", "Judul"},
	{"description", "Tagline"},
	{"categories", "Kategori"},
	{"tags", "Tag"},
	{"difficulty", "Tingkat instalasi"},
	{"verdict", "Putusan singkat"},
	{"pricing", "Label gratis/API key"},
	{"facts", "Fakta cepat"},
	{"media", "Screenshot"},
}

var topKeyRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*):`)

// mdParts splits a review file into its front matter keys (each with its
// indented lines) and the body.
func mdParts(s string) (map[string]string, string) {
	m := map[string]string{}
	fm, body, ok := splitFrontMatter(s)
	if !ok {
		return m, s
	}
	body = strings.TrimPrefix(body, "---\n")
	key := ""
	for _, line := range strings.Split(fm, "\n") {
		if g := topKeyRe.FindStringSubmatch(line); g != nil {
			key = g[1]
			m[key] = strings.TrimSpace(line[len(g[0]):])
			continue
		}
		if key != "" {
			m[key] += "\n" + line
		}
	}
	return m, body
}

// sections splits the body at "## " headings. The text before the first
// heading is stored under "".
func sections(body string) (map[string]string, []string) {
	m := map[string]string{}
	var order []string
	cur := ""
	var b strings.Builder
	flush := func() {
		if t := strings.TrimSpace(b.String()); t != "" || cur != "" {
			m[cur] = t
			order = append(order, cur)
		}
		b.Reset()
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			cur = strings.TrimSpace(line[3:])
			continue
		}
		b.WriteString(line + "\n")
	}
	flush()
	return m, order
}

func norm(s string) string { return strings.Join(strings.Fields(s), " ") }

func unq(s string) string { return strings.Trim(strings.TrimSpace(s), `"`) }

// recordEvents adds review events to an existing data file without touching
// the facts (for -from-json, where no fresh facts were fetched).
func recordEvents(dir, slug string, events []Change, now time.Time) error {
	d, err := loadData(dataPath(dir, slug))
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		d = &RepoData{} // history only; the first refresh fills the facts
	}
	d.History = addHistory(d.History, now, events)
	return saveData(dataPath(dir, slug), d)
}
