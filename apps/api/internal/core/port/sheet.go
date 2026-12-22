package port

import "context"

// SheetFetcher retrieves a Google Sheet's tab as CSV rows. Implementations must only
// ever contact docs.google.com with a URL built from sheetID/gid — never from a raw
// user-supplied URL — to avoid becoming a server-side request forgery vector.
type SheetFetcher interface {
	FetchCSV(ctx context.Context, sheetID, gid string) ([][]string, error)
}
