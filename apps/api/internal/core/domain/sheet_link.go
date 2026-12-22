package domain

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"zerebro/internal/enums"
)

// CatalogSheetLink remembers which Google Sheet an org linked for one importable
// entity (products, categories, or zones), so the owner can re-sync later without
// pasting the URL again.
type CatalogSheetLink struct {
	ID           int64
	OrgID        int64
	Entity       string
	SheetURL     string
	SheetID      string
	GID          string
	LastSyncedAt *time.Time
	LastRowCount *int
	LastError    *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

var (
	// pubSheetIDPattern must be tried before sheetIDPattern: a "publish to web" path
	// (/spreadsheets/d/e/{pubId}/pubhtml) would otherwise match sheetIDPattern first
	// and capture the literal segment "e" as if it were the sheet ID.
	pubSheetIDPattern = regexp.MustCompile(`^/spreadsheets/d/e/([a-zA-Z0-9_-]+)`)
	sheetIDPattern    = regexp.MustCompile(`^/spreadsheets/d/([a-zA-Z0-9_-]+)`)
	gidDigitsPattern  = regexp.MustCompile(`gid=([0-9]+)`)
)

// ParseGoogleSheetURL accepts any of the three link shapes a sheet owner might
// paste (address bar, Compartir button, or Publicar en la web) and extracts just the
// sheet identifier and tab (gid). It validates scheme and host strictly — callers
// must build the actual fetch URL from the returned parts via BuildGoogleSheetCSVURL,
// never from the raw input, so that no attacker-chosen host is ever contacted.
func ParseGoogleSheetURL(raw string) (sheetID string, gid string, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", ErrInvalidSheetURL
	}

	u, parseErr := url.Parse(trimmed)
	if parseErr != nil {
		return "", "", ErrInvalidSheetURL
	}
	if !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Host, enums.GoogleSheetsHost) {
		return "", "", ErrInvalidSheetURL
	}

	if m := pubSheetIDPattern.FindStringSubmatch(u.Path); m != nil {
		sheetID = m[1]
	} else if m := sheetIDPattern.FindStringSubmatch(u.Path); m != nil {
		sheetID = m[1]
	} else {
		return "", "", ErrInvalidSheetURL
	}

	gid = "0"
	// The tab selector usually lives in the URL fragment (#gid=123), which a browser
	// never sends to a server, so it has to be read client-side out of the full
	// pasted string. A handful of share links carry it as a query param instead.
	if m := gidDigitsPattern.FindStringSubmatch(u.Fragment); m != nil {
		gid = m[1]
	} else if m := gidDigitsPattern.FindStringSubmatch(u.RawQuery); m != nil {
		gid = m[1]
	}

	return sheetID, gid, nil
}

// BuildGoogleSheetCSVURL reconstructs the CSV export URL from scratch using only a
// sheet ID and gid already validated by ParseGoogleSheetURL. The host is a literal
// constant, never derived from user input, which is what makes this safe to fetch
// from the server: there is no code path from a pasted URL to an arbitrary host.
func BuildGoogleSheetCSVURL(sheetID, gid string) string {
	if gid == "" {
		gid = "0"
	}
	return "https://" + enums.GoogleSheetsHost + "/spreadsheets/d/" +
		url.PathEscape(sheetID) + "/export?format=csv&gid=" + url.QueryEscape(gid)
}
