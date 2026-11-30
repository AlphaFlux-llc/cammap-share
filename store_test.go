package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTripByteIdentical(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("{ \"units\": [1, 2],\n  \"note\": \"keep my spacing\" }")
	token, err := store.Create(body)
	if err != nil {
		t.Fatal(err)
	}
	if !ValidToken(token) {
		t.Fatalf("token %q is not a valid token shape", token)
	}
	got, err := store.Get(token)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("round trip changed bytes:\n got %q\nwant %q", got, body)
	}
	if store.Count() != 1 {
		t.Fatalf("count = %d, want 1", store.Count())
	}
}

func TestStoreTokensAreUniqueAndRandomShaped(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	lengths := map[int]bool{}
	for i := 0; i < 50; i++ {
		token, err := store.Create([]byte(`{"n":1}`))
		if err != nil {
			t.Fatal(err)
		}
		if seen[token] {
			t.Fatalf("token repeated: %q", token)
		}
		seen[token] = true
		if len(token) < tokenMinLen || len(token) > tokenMaxLen {
			t.Fatalf("token length %d outside %d..%d", len(token), tokenMinLen, tokenMaxLen)
		}
		lengths[len(token)] = true
	}
	if len(lengths) < 2 {
		t.Fatalf("50 tokens all drew the same length; lengths must vary per share")
	}
	if store.Count() != 50 {
		t.Fatalf("count = %d, want 50", store.Count())
	}
}

func TestStoreUnknownAndMalformedTokens(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{
		"AAAAAAAAAAAAAAA",                       // shortest shape, never created
		"AAAAAAAAAAAAAAAAAAAAAA",                // mid shape, never created
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", // longest shape, never created
		"short",
		"AAAAAAAAAAAAAA", // one under the minimum length
		"../../etc/passwd......",
		"AAAAAAAAAAAAAAAAAAAAA!", // bad character
		"",
	} {
		if _, err := store.Get(token); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get(%q) err = %v, want ErrNotFound", token, err)
		}
	}
}

func TestStoreIgnoresForeignFiles(t *testing.T) {
	dir := t.TempDir()
	foreign := []string{"README.txt", "notes.json", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA.json", "x.json"}
	for _, name := range foreign {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("foreign"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if store.Count() != 0 {
		t.Fatalf("count = %d, want 0 (foreign files must be ignored)", store.Count())
	}
	// Foreign files are left alone.
	for _, name := range foreign {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("foreign file %s was touched: %v", name, err)
		}
	}
}

func TestStoreSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"map":true}`)
	token, err := store.Create(body)
	if err != nil {
		t.Fatal(err)
	}
	again, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if again.Count() != 1 {
		t.Fatalf("count after reopen = %d, want 1", again.Count())
	}
	got, err := again.Get(token)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("bytes changed across reopen: %q", got)
	}
}

func TestStoreLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if isTempName(e.Name()) {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}
