// mockllm is a fake OpenAI-compatible /chat/completions server for local
// testing without an API key. It returns a fixed review, filled with the
// repo name it finds in the prompt, wrapped in ```json fences on purpose
// to exercise the parser. Set MOCK_REVIEW_FILE to return your own JSON.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var repoRe = regexp.MustCompile(`Repo: (\S+)`)

func main() {
	addr := ":9999"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}
	http.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("MOCK_KEY") != "" && r.Header.Get("Authorization") != "Bearer "+os.Getenv("MOCK_KEY") {
			w.WriteHeader(401)
			w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
			return
		}
		var req struct {
			Model    string                           `json:"model"`
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		user := ""
		for _, m := range req.Messages {
			if m.Role == "user" {
				user = m.Content
			}
		}
		name := "repo"
		if m := repoRe.FindStringSubmatch(user); m != nil {
			name = m[1][strings.LastIndex(m[1], "/")+1:]
		}
		log.Printf("model=%s prompt=%d chars repo=%s readme_included=%v", req.Model, len(user), name, strings.Contains(user, "--- README ---"))
		review := fmt.Sprintf(`{"title":%q,"tagline":"Contoh tagline dari mock AI untuk %s","summary":"Ringkasan contoh. Review ini dibuat server AI tiruan untuk pengujian.","category":"Sistem & HP","tags":["Gratis tanpa API","Teknis"],"difficulty":"Teknis","verdict":{"suitable_if":["Kamu suka ngoprek"],"skip_if":["Kamu butuh yang stabil"]},"audience":["Penghobi hardware","Developer"],"features":[{"name":"Fitur A","desc":"penjelasan A"},{"name":"Fitur B","desc":"penjelasan B"}],"specs":[{"label":"Hardware","value":"Contoh"}],"specs_note":"Spek diambil dari README.","pricing":{"free":true,"needs_api_key":false,"text":"Gratis dan open-source."},"install_steps":[{"title":"Clone repo","detail":"Ambil kodenya","command":"git clone https://github.com/x/%s"}],"pros":["Gratis"],"cons":["Masih awal"],"security_notes":["Cek skrip sebelum dijalankan"],"alternatives":[{"name":"Alt","desc":"alternatif","url":"javascript:alert(1)"}],"conclusion":"Kesimpulan contoh.","faq":[{"q":"Aman?","a":"Cek dulu."}],"quick_facts":[{"label":"Sumber tes","value":"mockllm"}]}`, name, name, name)
		if f := os.Getenv("MOCK_REVIEW_FILE"); f != "" {
			// Serve a hand-written review instead of the canned one (used for the demo page).
			b, err := os.ReadFile(f)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			review = string(b)
		}
		out := map[string]any{"id": "mock", "object": "chat.completion", "model": req.Model,
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop",
				"message": map[string]string{"role": "assistant", "content": "Berikut reviewnya:\n```json\n" + review + "\n```"}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	log.Printf("mock OpenAI-compatible server di %s/v1", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
