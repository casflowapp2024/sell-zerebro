package domain

import (
	"errors"
	"testing"
)

func TestParseGoogleSheetURLAddressBarFormat(t *testing.T) {
	sheetID, gid, err := ParseGoogleSheetURL(
		"https://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/edit#gid=123456789",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sheetID != "1aBcD3fGhIjKlMnOp" {
		t.Fatalf("unexpected sheetID: %q", sheetID)
	}
	if gid != "123456789" {
		t.Fatalf("unexpected gid: %q", gid)
	}
}

func TestParseGoogleSheetURLShareButtonFormat(t *testing.T) {
	sheetID, gid, err := ParseGoogleSheetURL(
		"https://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/edit?usp=sharing",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sheetID != "1aBcD3fGhIjKlMnOp" {
		t.Fatalf("unexpected sheetID: %q", sheetID)
	}
	if gid != "0" {
		t.Fatalf("expected default gid 0 when absent, got %q", gid)
	}
}

func TestParseGoogleSheetURLPublishedToWebFormat(t *testing.T) {
	sheetID, gid, err := ParseGoogleSheetURL(
		"https://docs.google.com/spreadsheets/d/e/2PACX-1vSomePublishedId/pubhtml",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sheetID != "2PACX-1vSomePublishedId" {
		t.Fatalf("unexpected sheetID: %q", sheetID)
	}
	if gid != "0" {
		t.Fatalf("expected default gid 0, got %q", gid)
	}
}

func TestParseGoogleSheetURLRejectsForeignHost(t *testing.T) {
	cases := []string{
		"https://evil.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/edit",
		"https://docs.google.com.evil.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/edit",
		"https://evil.com/?x=https://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp",
		// Userinfo confusion: the real host here is evil.com, not docs.google.com.
		"https://docs.google.com@evil.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/edit",
	}
	for _, raw := range cases {
		if _, _, err := ParseGoogleSheetURL(raw); !errors.Is(err, ErrInvalidSheetURL) {
			t.Fatalf("expected ErrInvalidSheetURL for %q, got %v", raw, err)
		}
	}
}

func TestParseGoogleSheetURLRejectsInternalNetworkTargets(t *testing.T) {
	cases := []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://zerebro-db:5432/",
		"https://169.254.169.254/spreadsheets/d/1aBcD3fGhIjKlMnOp",
		"ftp://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp",
	}
	for _, raw := range cases {
		if _, _, err := ParseGoogleSheetURL(raw); !errors.Is(err, ErrInvalidSheetURL) {
			t.Fatalf("expected ErrInvalidSheetURL for %q, got %v", raw, err)
		}
	}
}

func TestParseGoogleSheetURLRejectsGarbage(t *testing.T) {
	cases := []string{"", "not a url at all", "https://docs.google.com/document/d/abc/edit"}
	for _, raw := range cases {
		if _, _, err := ParseGoogleSheetURL(raw); !errors.Is(err, ErrInvalidSheetURL) {
			t.Fatalf("expected ErrInvalidSheetURL for %q, got %v", raw, err)
		}
	}
}

func TestBuildGoogleSheetCSVURL(t *testing.T) {
	got := BuildGoogleSheetCSVURL("1aBcD3fGhIjKlMnOp", "123")
	want := "https://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/export?format=csv&gid=123"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildGoogleSheetCSVURLDefaultsGidToZero(t *testing.T) {
	got := BuildGoogleSheetCSVURL("1aBcD3fGhIjKlMnOp", "")
	want := "https://docs.google.com/spreadsheets/d/1aBcD3fGhIjKlMnOp/export?format=csv&gid=0"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildGoogleSheetCSVURLAlwaysTargetsGoogleHost(t *testing.T) {
	// Even if a caller somehow passed a crafted "sheetID" containing URL-breaking
	// characters, PathEscape must keep the request pinned to docs.google.com.
	got := BuildGoogleSheetCSVURL("../../evil.com", "0")
	if !isHTTPSGoogleSheetsExportURL(got) {
		t.Fatalf("expected URL to stay scoped to docs.google.com, got %q", got)
	}
}

func isHTTPSGoogleSheetsExportURL(raw string) bool {
	const prefix = "https://docs.google.com/spreadsheets/d/"
	return len(raw) > len(prefix) && raw[:len(prefix)] == prefix
}
