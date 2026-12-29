package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type UserCredentialRecord struct {
	Username            string `json:"username"`
	Email               string `json:"email"`
	KavitaAPIKey        string `json:"kavitaApiKey,omitempty"`
	RomMAPIToken           string `json:"rommApiToken,omitempty"`
	RomMPassword           string `json:"rommPassword,omitempty"`
	RomMTokenScopesVersion int    `json:"rommTokenScopesVersion,omitempty"`
	JellyfinToken       string `json:"jellyfinToken,omitempty"`
	JellyfinUserID      string `json:"jellyfinUserId,omitempty"`
	KomgaAPIKey         string `json:"komgaApiKey,omitempty"`
	AudiobookshelfToken string `json:"audiobookshelfToken,omitempty"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	users map[string]UserCredentialRecord
}

func newStore(path string) (*Store, error) {
	s := &Store{
		path:  path,
		users: make(map[string]UserCredentialRecord),
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.users); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Get(username string) (UserCredentialRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.users[strings.ToLower(strings.TrimSpace(username))]
	return rec, ok
}

func (s *Store) Update(username string, fn func(rec *UserCredentialRecord)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(username))
	rec := s.users[key]
	if rec.Username == "" {
		rec.Username = strings.TrimSpace(username)
	}
	fn(&rec)
	s.users[key] = rec
	return s.persistLocked()
}

func (s *Store) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.users, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
