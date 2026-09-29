package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Stale yt-dlp HLS segment temps left by an interrupted attempt must not mark a
// download as incomplete once a finished video exists, and must be cleaned up.
func TestStaleFragmentTempsDoNotBlockCompletion(t *testing.T) {
	dir := t.TempDir()
	title := "Lucky Delivery Guy"
	final := filepath.Join(dir, title+".mp4")
	if err := os.WriteFile(final, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	fin, err := os.Stat(final)
	if err != nil {
		t.Fatal(err)
	}
	old := fin.ModTime().Add(-2 * time.Minute)

	stale := []string{
		filepath.Join(dir, title+".mp4.part-Frag159"),
		filepath.Join(dir, title+".mp4.part-Frag160"),
		filepath.Join(dir, title+".mp4.part-Frag186"),
		filepath.Join(dir, "."+title+".mp4.part-Frag2.part"),
	}
	for _, p := range stale {
		if err := os.WriteFile(p, []byte("seg"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	// A segment newer than the finished file is still in flight and must survive.
	fresh := filepath.Join(dir, title+".mp4.part-Frag999")
	if err := os.WriteFile(fresh, []byte("seg"), 0o644); err != nil {
		t.Fatal(err)
	}

	notBefore := fin.ModTime().Add(-time.Hour)
	if titleHasIncompleteInRoot(dir, title, notBefore) {
		t.Fatal("stale segment temps must not mark the download incomplete")
	}

	purgeStaleFragmentTemps([]string{dir}, final)

	for _, p := range stale {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s should have been purged", filepath.Base(p))
		}
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatal("in-flight segment newer than the video must be preserved")
	}
	if _, err := os.Stat(final); err != nil {
		t.Fatal("finished video must survive the purge")
	}
}

// A genuine in-progress .part must still block completion.
func TestGenuinePartStillBlocksCompletion(t *testing.T) {
	dir := t.TempDir()
	title := "Real Incomplete"
	if err := os.WriteFile(filepath.Join(dir, title+".mp4"), []byte("v"), 0o644); err != nil {
		t.Fatal(err)
	}
	part := filepath.Join(dir, "."+title+".mp4.part")
	if err := os.WriteFile(part, []byte("partial"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !titleHasIncompleteInRoot(dir, title, time.Now().Add(-time.Hour)) {
		t.Fatal("a genuine .part must still mark the download incomplete")
	}
}
