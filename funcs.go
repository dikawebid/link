package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"time"
)

var bulan = []string{"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

var funcs = template.FuncMap{
	"date": func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return fmt.Sprintf("%d %s %d", t.Day(), bulan[t.Month()], t.Year())
	},
	"num": func(n int) string { // 1064 -> 1.064
		s := fmt.Sprint(n)
		var b strings.Builder
		for i, c := range s {
			if i > 0 && (len(s)-i)%3 == 0 {
				b.WriteByte('.')
			}
			b.WriteRune(c)
		}
		return b.String()
	},
	"seq": func(i int) string { return fmt.Sprintf("%02d", i) },
	// safeURL only lets http(s) links through, so a model can't inject javascript: links.
	"safeURL": func(s string) string {
		u, err := url.Parse(strings.TrimSpace(s))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return ""
		}
		return u.String()
	},
}

func jsonIndent(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }
