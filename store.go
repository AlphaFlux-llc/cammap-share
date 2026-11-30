package main

import (
	"crypto/rand"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"sync/atomic"
)

// Token lengths, in base64url characters. Each new share draws its
// own length uniformly at random between these bounds (David's call,
// 2026-11-30: more combinations as sharing grows). Even the shortest
// token carries about 90 bits; the longest about 222. Tokens are
// never sequential and never derived from the map content, so
// changing one character of a link lands nowhere.
const (
	tokenMinLen = 15
	tokenMaxLen = 37
)

// ErrNotFound is returned when no share file exists for a token.
var ErrNotFound = errors.New("share not found")

// Store keeps shares as one file per share in a directory:
// <token>.json holding the exact bytes that were posted. Writes go
// to a temp file in the same directory and rename into place, so a
// crash mid-write never leaves a torn share behind.
type Store struct {
	dir   string
	count atomic.Int64
}

// NewStore opens (creating if needed) the share directory, clears any
// temp files a crash left behind, and counts the shares already on
// disk. Files that do not match the share name shape are foreign and
// are ignored, never read and never deleted.
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var n int64
	for _, e := range entries {
		name := e.Name()
		if isTempName(name) {
			// A temp file only exists if a write died before its
			// rename. It was never a share; clear it.
			_ = os.Remove(filepath.Join(dir, name))
			continue
		}
		if e.Type().IsRegular() && isShareName(name) {
			n++
		}
	}
	s.count.Store(n)
	return s, nil
}

// Count reports how many shares exist.
func (s *Store) Count() int64 { return s.count.Load() }

// Create stores body under a fresh random token and returns the
// token. If the token somehow collides with an existing share, it
// draws again rather than overwriting: shares are immutable.
func (s *Store) Create(body []byte) (string, error) {
	for {
		token, err := newToken()
		if err != nil {
			return "", err
		}
		path := s.path(token)
		if _, err := os.Stat(path); err == nil {
			continue // collision: draw a new token
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if err := s.writeAtomic(path, body); err != nil {
			return "", err
		}
		s.count.Add(1)
		return token, nil
	}
}

// Get returns the exact stored bytes for a token.
func (s *Store) Get(token string) ([]byte, error) {
	if !ValidToken(token) {
		return nil, ErrNotFound
	}
	body, err := os.ReadFile(s.path(token))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Store) path(token string) string {
	return filepath.Join(s.dir, token+".json")
}

// writeAtomic writes body to a temp file in the share directory,
// syncs it, and renames it onto path.
func (s *Store) writeAtomic(path string, body []byte) error {
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op after rename
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// tokenAlphabet is the base64url character set, in encoding order.
const tokenAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// newToken draws a fresh random token: first a length, uniformly
// between tokenMinLen and tokenMaxLen, then that many characters,
// each uniform over the alphabet. Characters come from crypto/rand
// bytes by rejection sampling (only bytes under 192 are used, and
// 192 is a multiple of 64, so no character is favored).
func newToken() (string, error) {
	span := int64(tokenMaxLen - tokenMinLen + 1)
	n, err := rand.Int(rand.Reader, big.NewInt(span))
	if err != nil {
		return "", err
	}
	length := tokenMinLen + int(n.Int64())
	out := make([]byte, 0, length)
	buf := make([]byte, 2*length)
	for len(out) < length {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, b := range buf {
			if b >= 192 {
				continue
			}
			out = append(out, tokenAlphabet[int(b)%64])
			if len(out) == length {
				break
			}
		}
	}
	return string(out), nil
}

// ValidToken reports whether token has the shape of a share token:
// between tokenMinLen and tokenMaxLen base64url characters. Anything
// else is not a token and is answered 404 without touching the disk,
// which also keeps path tricks out of the file lookup.
func ValidToken(token string) bool {
	if len(token) < tokenMinLen || len(token) > tokenMaxLen {
		return false
	}
	for _, c := range token {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// isShareName reports whether a directory entry name is a share file.
func isShareName(name string) bool {
	if filepath.Ext(name) != ".json" {
		return false
	}
	return ValidToken(name[:len(name)-len(".json")])
}

// isTempName reports whether a directory entry is one of this
// service's temp write files.
func isTempName(name string) bool {
	return len(name) > 5 && name[:5] == ".tmp-"
}
