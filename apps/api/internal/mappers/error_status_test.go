package mappers

import (
	"net/http"
	"testing"
)

// TestEveryTranslatedErrorHasAnExplicitStatus guards against the exact bug this
// session shipped and then caught by actually running the app: a new domain error
// gets added to errors.go and a Spanish translation in error_message_es.go, but
// nobody remembers to add it to errorStatusMap too. Without an entry there,
// HTTPStatusForError silently falls back to 500, and handleError's `status >=
// StatusInternalServerError` branch then replaces the translated Spanish message with
// the generic "internal server error" before it ever reaches the client — so a
// perfectly good, user-facing validation error (like "the store is closed") comes out
// as an opaque crash. Every error translated for end users must resolve to a real
// 4xx/5xx-but-not-500 status.
func TestEveryTranslatedErrorHasAnExplicitStatus(t *testing.T) {
	for domainErr := range userMessageES {
		status := HTTPStatusForError(domainErr)
		if status == http.StatusInternalServerError {
			t.Errorf(
				"%v has a Spanish translation but no entry in errorStatusMap, so it resolves to 500 "+
					"and handleError discards its message — add it to errorStatusMap in error_status.go",
				domainErr,
			)
		}
	}
}
