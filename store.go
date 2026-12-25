package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Store keeps one JSON file per review in DATA_DIR. Simple enough for a
// prototype; swap for SQLite/Postgres when the catalog grows.
type Store struct {
	dir string
	mu  sync.RWMutex
}

var slugClean = regexp.MustCompile(`[^a-z0-9-]+`)

func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func cleanSlug(s string) string {
	s = slugClean.ReplaceAllString(strings.ToLower(s), "-")
	return strings.Trim(s, "-")
}

// SlugFor gives /repo/<name> like the example site, and owner-name when a
// different owner already took the short name.
func (s *Store) SlugFor(owner, repo string) string {
	short := cleanSlug(repo)
	if r, err := s.Get(short); err == nil && !strings.EqualFold(r.Repo.Owner, owner) {
		return cleanSlug(owner + "-" + repo)
	}
	return short
}

// FindByRepo returns an existing review of owner/repo, if any.
func (s *Store) FindByRepo(owner, repo, fullName string) (*Review, error) {
	for _, slug := range []string{cleanSlug(repo), cleanSlug(owner + "-" + repo)} {
		if r, err := s.Get(slug); err == nil && strings.EqualFold(r.Repo.FullName, fullName) {
			return r, nil
		}
	}
	return nil, os.ErrNotExist
}

func (s *Store) path(slug string) (string, error) {
	if slug == "" || cleanSlug(slug) != slug {
		return "", errors.New("slug tidak valid")
	}
	return filepath.Join(s.dir, slug+".json"), nil
}

func (s *Store) Get(slug string) (*Review, error) {
	p, err := s.path(slug)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var r Review
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) Save(r *Review) error {
	p, err := s.path(r.Slug)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (s *Store) List() []*Review {
	s.mu.RLock()
	entries, _ := os.ReadDir(s.dir)
	s.mu.RUnlock()
	var out []*Review
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if r, err := s.Get(strings.TrimSuffix(e.Name(), ".json")); err == nil {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GeneratedAt.After(out[j].GeneratedAt) })
	return out
}
