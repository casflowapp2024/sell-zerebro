package mappers

import (
	"errors"
	"testing"

	"zerebro/internal/core/domain"
)

func TestUserMessageForErrorReturnsSpanishForKnownDomainErrors(t *testing.T) {
	got := UserMessageForError(domain.ErrInsufficientStock)
	if got != "Ya no tenemos suficientes unidades de este producto." {
		t.Fatalf("unexpected message: %q", got)
	}
}

func TestUserMessageForErrorMatchesWrappedErrors(t *testing.T) {
	wrapped := errors.Join(domain.ErrStoreClosed, errors.New("context"))
	got := UserMessageForError(wrapped)
	if got != userMessageES[domain.ErrStoreClosed] {
		t.Fatalf("expected wrapped error to resolve via errors.Is, got %q", got)
	}
}

func TestUserMessageForErrorFallsBackForUnmappedErrors(t *testing.T) {
	got := UserMessageForError(errors.New("some internal plumbing failure"))
	if got != genericUserMessageES {
		t.Fatalf("expected generic fallback, got %q", got)
	}
}

func TestUserMessageForErrorNeverLeaksEnglishText(t *testing.T) {
	for domainErr, spanish := range userMessageES {
		if spanish == domainErr.Error() {
			t.Fatalf("message for %v was not translated (matches the English sentinel text)", domainErr)
		}
	}
}
