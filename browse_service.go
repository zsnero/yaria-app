// BrowseService provides YouTube browse/search for the free Yaria tab.
// It uses yt-dlp (already managed by DepsService) for search and metadata.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type BrowseService struct {
	ctx     context.Context
	depsDir string
	mu      sync.Mutex
	cache   map[string]browseCacheEntry
}

type browseCacheEntry struct {
	results   []map[string]interface{}
	fetchedAt time.Time
}

const browseCacheTTL = 10 * time.Minute

func NewBrowseService() *BrowseService {
	return &BrowseService{
		depsDir: filepath.Join(appDataDir(), "dependencies"),
		cache:   make(map[string]browseCacheEntry),
	}
}

func (b *BrowseService) startup(ctx context.Context) {
	b.ctx = ctx
}

func (b *BrowseService) ytDlpPath() string {
	name := "yt-dlp"
	if runtime.GOOS == "windows" {
		name = "yt-dlp.exe"
	}
	// Prefer managed dependency
	p := filepath.Join(b.depsDir, name)
	if _, err := exec.LookPath(p); err == nil {
		return p
	}
	if _, err := exec.Command(p, "--version").Output(); err == nil {
		return p
	}
	if lp, err := exec.LookPath(name); err == nil {
		return lp
	}
	if lp, err := exec.LookPath("yt-dlp"); err == nil {
		return lp
	}
	return name
}

func (b *BrowseService) SearchYouTube(query string, limit int) map[string]interface{} {
	query = strings.TrimSpace(query)
	if query == "" {
		return map[string]interface{}{"error": "empty query", "results": []interface{}{}}
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 120 {
		limit = 120
	}

	cacheKey := fmt.Sprintf("%s|%d", strings.ToLower(query), limit)
	b.mu.Lock()
	if e, ok := b.cache[cacheKey]; ok && time.Since(e.fetchedAt) < browseCacheTTL {
		b.mu.Unlock()
		return map[string]interface{}{"results": e.results}
	}
	b.mu.Unlock()

	ytDlp := b.ytDlpPath()
	searchExpr := fmt.Sprintf("ytsearch%d:%s", limit, query)
	args := []string{
		"-J",
		"--flat-playlist",
		"--no-warnings",
		"--no-check-certificates",
		"--skip-download",
		searchExpr,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ytDlp, args...)
	hideConsole(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		if ctx.Err() == context.DeadlineExceeded {
			msg = "Search timed out. Please try again."
		}
		return map[string]interface{}{"error": msg, "results": []interface{}{}}
	}

	var payload struct {
		Entries []map[string]interface{} `json:"entries"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		return map[string]interface{}{"error": "Failed to parse search results: " + err.Error(), "results": []interface{}{}}
	}

	results := make([]map[string]interface{}, 0, len(payload.Entries))
	for _, e := range payload.Entries {
		if e == nil {
			continue
		}
		id, _ := e["id"].(string)
		title, _ := e["title"].(string)
		if title == "" || id == "" {
			continue
		}
		url, _ := e["url"].(string)
		webpage, _ := e["webpage_url"].(string)
		if webpage == "" {
			// ytsearch flat-playlist often gives id and url as id
			if strings.HasPrefix(url, "http") {
				webpage = url
			} else {
				webpage = "https://www.youtube.com/watch?v=" + id
			}
		}
		uploader, _ := e["uploader"].(string)
		if uploader == "" {
			uploader, _ = e["channel"].(string)
		}
		duration := 0.0
		switch v := e["duration"].(type) {
		case float64:
			duration = v
		case int:
			duration = float64(v)
		}
		viewCount := int64(0)
		switch v := e["view_count"].(type) {
		case float64:
			viewCount = int64(v)
		}
		thumbnail, _ := e["thumbnail"].(string)
		if thumbnail == "" {
			if thumbs, ok := e["thumbnails"].([]interface{}); ok && len(thumbs) > 0 {
				if t, ok := thumbs[len(thumbs)-1].(map[string]interface{}); ok {
					thumbnail, _ = t["url"].(string)
				}
			}
		}
		if thumbnail == "" && id != "" {
			thumbnail = "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg"
		}

		results = append(results, map[string]interface{}{
			"id":         id,
			"title":      title,
			"url":        webpage,
			"thumbnail":  thumbnail,
			"duration":   duration,
			"uploader":   uploader,
			"view_count": viewCount,
		})
	}

	b.mu.Lock()
	b.cache[cacheKey] = browseCacheEntry{results: results, fetchedAt: time.Now()}
	b.mu.Unlock()

	return map[string]interface{}{"results": results}
}
