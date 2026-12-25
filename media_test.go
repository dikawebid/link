package main

import "testing"

func TestExtractMedia(t *testing.T) {
	readme := `<h1><a href="assets/logo.svg#gh-light-mode-only"><img src="assets/logo-black.svg" width="216"></a></h1>
[![CI](https://github.com/o/r/actions/workflows/ci.yml/badge.svg)](x) ![stars](https://img.shields.io/github/stars/o/r)
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/overview-dark.webp">
  <img src="assets/readme/overview.webp" alt="Overview">
</picture>
![Layar utama](./docs/screen.png "judul")
<img src="https://github.com/o/r/blob/main/docs/shot2.jpg?raw=true" alt="Shot 2" width="600">
<img src="icon.png" width="32">

https://github.com/user-attachments/assets/0f1e2d3c-4b5a-6978-8a9b-0c1d2e3f4a5b

Demo: https://www.youtube.com/watch?v=dQw4w9WgXcQ
![dup](docs/screen.png)
![evil](javascript:alert(1)) ![up](../../etc/passwd.png)
`
	got := ExtractMedia("o", "r", readme)
	want := []Media{
		{"image", "https://raw.githubusercontent.com/o/r/HEAD/assets/readme/overview.webp", "Overview"},
		{"image", "https://raw.githubusercontent.com/o/r/HEAD/docs/screen.png", "Layar utama"},
		{"image", "https://raw.githubusercontent.com/o/r/main/docs/shot2.jpg", "Shot 2"},
		{"video", "https://github.com/user-attachments/assets/0f1e2d3c-4b5a-6978-8a9b-0c1d2e3f4a5b", ""},
		{"youtube", "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ", ""},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d items: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v want %+v", i, got[i], want[i])
		}
	}
}
