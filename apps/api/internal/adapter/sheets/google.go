// Package sheets implements port.SheetFetcher against Google Sheets' CSV export
// endpoint. This is the one place in the codebase that fetches a resource built
// (in part) from end-user input, so every function here exists to keep that fetch
// pinned to a single, hardcoded, trusted host — see the comments inline.
package sheets

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/enums"
)

type Client struct {
	httpClient *http.Client
}

func New() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: time.Duration(enums.SheetFetchTimeoutMS) * time.Millisecond,
			// A legitimate public sheet's export request gets a 307 from
			// docs.google.com to a dynamically-named *.googleusercontent.com host
			// that actually serves the CSV — that redirect has to be allowed or the
			// feature can't work at all. A private sheet's export instead redirects
			// to a Google login page on a different host, which this still blocks.
			// Either way the redirect target is chosen by Google's server, never by
			// the sheetID/gid in the request we sent, so widening the allowlist to
			// Google's own CDN suffix does not reopen the SSRF the host check closes.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if !strings.EqualFold(req.URL.Scheme, "https") || !isTrustedSheetHost(req.URL.Host) {
					return fmt.Errorf("refusing redirect to untrusted host %q", req.URL.Host)
				}
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

func (c *Client) FetchCSV(ctx context.Context, sheetID, gid string) ([][]string, error) {
	// BuildGoogleSheetCSVURL is the only source of the request URL: it is assembled
	// from a regex-validated sheetID/gid, never from the raw link the owner pasted,
	// so this request can never be steered at an attacker-chosen host.
	targetURL := domain.BuildGoogleSheetCSVURL(sheetID, gid)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, domain.ErrSheetNotAccessible
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, domain.ErrSheetNotAccessible
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, domain.ErrSheetNotAccessible
	}

	contentType := resp.Header.Get("Content-Type")
	if !isTextualContentType(contentType) {
		return nil, domain.ErrSheetNotAccessible
	}

	limited := io.LimitReader(resp.Body, enums.MaxSheetCSVBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, domain.ErrSheetNotAccessible
	}
	if len(data) > enums.MaxSheetCSVBytes {
		return nil, domain.ErrSheetTooLarge
	}

	reader := csv.NewReader(strings.NewReader(string(data)))
	// A sheet's rows legitimately vary in width (trailing empty cells get dropped by
	// Sheets' own CSV export), so don't enforce a fixed field count per row.
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, domain.ErrSheetNotAccessible
	}

	return rows, nil
}

func isTrustedSheetHost(host string) bool {
	if strings.EqualFold(host, enums.GoogleSheetsHost) {
		return true
	}
	lower := strings.ToLower(host)
	return lower == strings.TrimPrefix(enums.GoogleUserContentHostSuffix, ".") ||
		strings.HasSuffix(lower, enums.GoogleUserContentHostSuffix)
}

func isTextualContentType(contentType string) bool {
	base, _, _ := strings.Cut(contentType, ";")
	base = strings.TrimSpace(strings.ToLower(base))
	switch base {
	case "text/csv", "text/plain", "application/csv", "application/vnd.ms-excel":
		return true
	default:
		return false
	}
}
