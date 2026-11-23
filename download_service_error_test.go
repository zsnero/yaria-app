package main

import (
	"strings"
	"testing"
)

func TestClassifyErrorHTTP403IsNotAgeRestricted(t *testing.T) {
	// yt-dlp reports this for a plain forbidden CDN response. "webpage" contains
	// the substring "age", which used to make this look like an age gate.
	errMsg := "ERROR: [generic] index-s2160p-v1-a1.m3u8: Unable to download webpage: HTTP Error 403: Forbidden"
	typ, msg := classifyError(errMsg, "https://moon.example.top/vd/abc/index-s2160p-v1-a1.m3u8?s=token")

	if typ != "http_forbidden" {
		t.Fatalf("type = %q, want http_forbidden (msg %q)", typ, msg)
	}
	if strings.Contains(strings.ToLower(msg), "age-restricted") {
		t.Fatalf("403 wrongly reported as age restriction: %q", msg)
	}
	if strings.Contains(msg, "YouTube") {
		t.Fatalf("non-YouTube 403 must not mention YouTube: %q", msg)
	}
	if !strings.Contains(msg, "403") {
		t.Fatalf("message should mention the 403 status: %q", msg)
	}
}

func TestClassifyErrorYouTube403SuggestsLogin(t *testing.T) {
	typ, msg := classifyError("ERROR: Unable to download webpage: HTTP Error 403: Forbidden", "https://www.youtube.com/watch?v=abc")
	if typ != "auth" {
		t.Fatalf("type = %q, want auth", typ)
	}
	if !strings.Contains(msg, "YouTube") {
		t.Fatalf("YouTube 403 should suggest logging into YouTube: %q", msg)
	}
}

func TestClassifyErrorAgeRestriction(t *testing.T) {
	typ, msg := classifyError("ERROR: This video is age-restricted; sign in to confirm your age", "https://www.youtube.com/watch?v=abc")
	if typ != "age_restricted" {
		t.Fatalf("type = %q, want age_restricted", typ)
	}
	if !strings.Contains(msg, "YouTube") {
		t.Fatalf("YouTube age hint expected: %q", msg)
	}

	typ, msg = classifyError("ERROR: age-restricted content", "https://example.com/video/1")
	if typ != "age_restricted" {
		t.Fatalf("type = %q, want age_restricted", typ)
	}
	if strings.Contains(msg, "YouTube") {
		t.Fatalf("non-YouTube age hint must not mention YouTube: %q", msg)
	}
}

func TestClassifyErrorAgeSubstringDoesNotTrigger(t *testing.T) {
	for _, errMsg := range []string{
		"ERROR: usage: yt-dlp [OPTIONS] URL [URL...]",
		"ERROR: could not parse message",
		"ERROR: failed to write package",
		"ERROR: stage 2 failed",
	} {
		typ, _ := classifyError(errMsg, "https://example.com/video")
		if typ == "age_restricted" {
			t.Fatalf("%q wrongly classified as age_restricted", errMsg)
		}
	}
}

func TestClassifyErrorOtherHTTPStatuses(t *testing.T) {
	cases := []struct {
		errMsg string
		want   string
	}{
		{"ERROR: HTTP Error 404: Not Found", "not_found"},
		{"ERROR: HTTP Error 410: Gone", "not_found"},
		{"ERROR: HTTP Error 429: Too Many Requests", "rate_limit"},
		{"ERROR: HTTP Error 401: Unauthorized", "auth"},
	}
	for _, tc := range cases {
		got, msg := classifyError(tc.errMsg, "https://example.com/video")
		if got != tc.want {
			t.Fatalf("classifyError(%q) = %q (%q), want %q", tc.errMsg, got, msg, tc.want)
		}
	}
}

func TestClassifyErrorUnknownShowsRealError(t *testing.T) {
	errMsg := "ERROR: something site-specific went wrong"
	typ, msg := classifyError(errMsg, "https://example.com/video")
	if typ != "unknown" {
		t.Fatalf("type = %q, want unknown", typ)
	}
	if msg != errMsg {
		t.Fatalf("unknown errors should surface the real message, got %q", msg)
	}
}
