package main

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Review is everything one review page shows. The AI fills the content
// fields; Repo holds facts taken straight from GitHub, never from the AI.
type Review struct {
	Slug        string    `json:"slug"`
	Repo        RepoInfo  `json:"repo"`
	GeneratedAt time.Time `json:"generated_at"`
	Model       string    `json:"model"`

	Title       string     `json:"title"`
	Tagline     string     `json:"tagline"`
	Summary     string     `json:"summary"`
	Category    string     `json:"category"`
	Tags        []string   `json:"tags"`
	Difficulty  string     `json:"difficulty"`
	Verdict     Verdict    `json:"verdict"`
	Audience    []string   `json:"audience"`
	Features    []NameDesc `json:"features"`
	Specs       []LabelVal `json:"specs"`
	SpecsNote   string     `json:"specs_note"`
	Pricing     Pricing    `json:"pricing"`
	Install     []Step     `json:"install_steps"`
	Pros        []string   `json:"pros"`
	Cons        []string   `json:"cons"`
	Security    []string   `json:"security_notes"`
	Alternative []NameDesc `json:"alternatives"`
	Conclusion  string     `json:"conclusion"`
	FAQ         []QA       `json:"faq"`
	ExtraFacts  []LabelVal `json:"quick_facts"`
	Media       []Media    `json:"media,omitempty"` // from the README, not from the AI
}

type Verdict struct {
	SuitableIf []string `json:"suitable_if"`
	SkipIf     []string `json:"skip_if"`
}

type NameDesc struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	URL  string `json:"url,omitempty"`
}

type LabelVal struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Pricing struct {
	Free        bool   `json:"free"`
	NeedsAPIKey bool   `json:"needs_api_key"`
	Text        string `json:"text"`
}

type Step struct {
	Title   string `json:"title"`
	Detail  string `json:"detail"`
	Command string `json:"command"`
}

type QA struct {
	Q string `json:"q"`
	A string `json:"a"`
}

// reviewSchema is shown to the model so it knows the exact JSON shape.
const reviewSchema = `{
  "title": "nama tool, singkat",
  "tagline": "satu kalimat: tool ini apa",
  "summary": "1 paragraf penjelasan lebih panjang",
  "category": "satu kategori, mis. AI & LLM, Dev Tools, Sistem & HP, Media, Produktivitas, Keamanan, Self-hosted",
  "tags": ["2-4 label pendek, mis. Gratis tanpa API, Butuh GPU, Self-hosted"],
  "difficulty": "Pemula | Menengah | Teknis",
  "verdict": {"suitable_if": ["..."], "skip_if": ["..."]},
  "audience": ["siapa yang cocok pakai, 2-4 poin"],
  "features": [{"name": "fitur", "desc": "penjelasan singkat"}],
  "specs": [{"label": "OS / hardware / RAM / dependensi", "value": "..."}],
  "specs_note": "catatan cek fakta untuk spek, kosongkan jika tidak ada",
  "pricing": {"free": true, "needs_api_key": false, "text": "penjelasan gratis atau bayar"},
  "install_steps": [{"title": "langkah", "detail": "penjelasan", "command": "perintah shell jika ada, atau kosong"}],
  "pros": ["..."],
  "cons": ["..."],
  "security_notes": ["..."],
  "alternatives": [{"name": "nama", "desc": "bedanya apa", "url": "link jika disebut di README, atau kosong"}],
  "conclusion": "1 paragraf kesimpulan",
  "faq": [{"q": "pertanyaan", "a": "jawaban"}],
  "quick_facts": [{"label": "fakta penting lain dari README", "value": "..."}]
}`

func buildMessages(r RepoInfo, readme, lang string) []chatMessage {
	langName := "Bahasa Indonesia yang santai tapi jelas"
	if strings.ToLower(lang) == "en" {
		langName = "clear, casual English"
	}
	system := "Kamu penulis katalog link berisi review repo, aplikasi, dan situs web. Tugasmu menulis review yang jujur dan praktis " +
		"untuk satu repo, hanya berdasarkan metadata dan README yang diberikan. Aturan:\n" +
		"- Jangan mengarang angka, benchmark, harga, atau fitur yang tidak ada di sumber. Kalau tidak tahu, tulis bahwa sumber tidak menyebutkannya.\n" +
		"- Klaim performa ditulis sebagai klaim proyek, bukan fakta.\n" +
		"- Kalau sumbernya halaman web biasa (bukan repo), review produk atau tool yang dibahas halaman itu; untuk bagian yang tidak dibahas halaman, isi seadanya atau kosongkan, jangan menebak.\n" +
		"- Tulis dalam " + langName + ".\n" +
		"- Balas HANYA dengan satu objek JSON valid, tanpa markdown, persis dengan bentuk berikut:\n" + reviewSchema

	var b strings.Builder
	kind := map[string]string{"github": "repo GitHub", "gitlab": "repo GitLab", "gitea": "repo " + r.Host, "web": "halaman web"}[r.Source]
	if kind == "" {
		kind = "repo GitHub"
	}
	b.WriteString("Repo: " + r.FullName + "\n")
	b.WriteString("Jenis sumber: " + kind + "\n")
	b.WriteString("URL: " + r.HTMLURL + "\n")
	if r.Description != "" {
		b.WriteString("Deskripsi GitHub: " + r.Description + "\n")
	}
	if r.Language != "" {
		b.WriteString("Bahasa utama: " + r.Language + "\n")
	}
	if r.License != "" {
		b.WriteString("Lisensi: " + r.License + "\n")
	}
	if len(r.Topics) > 0 {
		b.WriteString("Topik: " + strings.Join(r.Topics, ", ") + "\n")
	}
	if r.Homepage != "" {
		b.WriteString("Homepage: " + r.Homepage + "\n")
	}
	if r.MetaAvailable {
		b.WriteString("Stars: " + itoa(r.Stars) + ", Forks: " + itoa(r.Forks) + "\n")
		b.WriteString("Dibuat: " + r.CreatedAt.Format("2006-01-02") + ", push terakhir: " + r.PushedAt.Format("2006-01-02") + "\n")
		if r.LatestRelease != "" {
			b.WriteString("Rilis terbaru: " + r.LatestRelease + "\n")
		} else {
			b.WriteString("Rilis resmi: belum ada\n")
		}
	}
	if r.Source == "web" {
		b.WriteString("\n--- ISI HALAMAN ---\n")
	} else {
		b.WriteString("\n--- README ---\n")
	}
	b.WriteString(readme)

	return []chatMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: b.String()},
	}
}

// parseReviewJSON pulls the JSON object out of a model reply. Many
// OpenAI-compatible servers wrap it in ```json fences or add a sentence.
func parseReviewJSON(content string) (*Review, error) {
	s := strings.TrimSpace(content)
	if i := strings.Index(s, "```"); i >= 0 {
		s = s[i+3:]
		s = strings.TrimPrefix(s, "json")
		if j := strings.LastIndex(s, "```"); j >= 0 {
			s = s[:j]
		}
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return nil, errors.New("balasan AI tidak berisi objek JSON")
	}
	var rv Review
	if err := json.Unmarshal([]byte(s[start:end+1]), &rv); err != nil {
		return nil, errors.New("JSON dari AI tidak valid: " + err.Error())
	}
	if strings.TrimSpace(rv.Title) == "" && strings.TrimSpace(rv.Summary) == "" {
		return nil, errors.New("JSON dari AI kosong (tidak ada title/summary)")
	}
	return &rv, nil
}

// Section is one numbered block on the page. Empty sections are skipped
// so the numbering stays 01, 02, 03... like the example site.
type Section struct {
	N     int
	ID    string
	Title string
}

func (r *Review) Sections() []Section {
	all := []struct {
		id, title string
		ok        bool
	}{
		{"cocok", "Cocok buat siapa?", len(r.Audience) > 0},
		{"fitur", "Fitur yang paling kepakai", len(r.Features) > 0},
		{"spek", "Spek dan kompatibilitas", len(r.Specs) > 0},
		{"harga", "Gratis atau bayar?", r.Pricing.Text != ""},
		{"install", "Cara install", len(r.Install) > 0},
		{"plusminus", "Plus dan minusnya", len(r.Pros)+len(r.Cons) > 0},
		{"keamanan", "Catatan keamanan", len(r.Security) > 0},
		{"alternatif", "Alternatif lain", len(r.Alternative) > 0},
		{"kesimpulan", "Kesimpulan", r.Conclusion != ""},
		{"faq", "Yang sering ditanyakan", len(r.FAQ) > 0},
	}
	var out []Section
	for _, s := range all {
		if s.ok {
			out = append(out, Section{N: len(out) + 1, ID: s.id, Title: s.title})
		}
	}
	return out
}
