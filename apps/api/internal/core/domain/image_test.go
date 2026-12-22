package domain

import (
	"errors"
	"strings"
	"testing"

	"zerebro/internal/enums"
)

var pngHeaderBytes = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13}

func TestPrepareImageUploadUnknownKind(t *testing.T) {
	if _, _, err := PrepareImageUpload(1, pngHeaderBytes, "banana"); !errors.Is(err, ErrBadInput) {
		t.Fatalf("expected ErrBadInput for unknown kind, got %v", err)
	}
}

func TestPrepareImageUploadLogo(t *testing.T) {
	oversized := make([]byte, enums.MaxLogoImageBytes+1)
	if _, _, err := PrepareImageUpload(1, oversized, enums.ImageKindLogo); !errors.Is(err, ErrLogoImageTooLarge) {
		t.Fatalf("expected ErrLogoImageTooLarge, got %v", err)
	}

	key, contentType, err := PrepareImageUpload(42, pngHeaderBytes, enums.ImageKindLogo)
	if err != nil {
		t.Fatalf("expected valid logo upload, got %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("expected image/png, got %q", contentType)
	}
	if !strings.HasPrefix(key, "orgs/42/logos/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key format: %q", key)
	}
}

func TestPrepareImageUploadBanner(t *testing.T) {
	oversized := make([]byte, enums.MaxBannerImageBytes+1)
	if _, _, err := PrepareImageUpload(1, oversized, enums.ImageKindBanner); !errors.Is(err, ErrBannerImageTooLarge) {
		t.Fatalf("expected ErrBannerImageTooLarge, got %v", err)
	}

	key, contentType, err := PrepareImageUpload(42, pngHeaderBytes, enums.ImageKindBanner)
	if err != nil {
		t.Fatalf("expected valid banner upload, got %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("expected image/png, got %q", contentType)
	}
	if !strings.HasPrefix(key, "orgs/42/banners/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key format: %q", key)
	}
}

func TestPrepareImageUploadPaymentProof(t *testing.T) {
	oversized := make([]byte, enums.MaxPaymentProofImageBytes+1)
	if _, _, err := PrepareImageUpload(1, oversized, enums.ImageKindPaymentProof); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}

	key, contentType, err := PrepareImageUpload(42, pngHeaderBytes, enums.ImageKindPaymentProof)
	if err != nil {
		t.Fatalf("expected valid payment proof upload, got %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("expected image/png, got %q", contentType)
	}
	if !strings.HasPrefix(key, "orgs/42/payment-proofs/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key format: %q", key)
	}
}
