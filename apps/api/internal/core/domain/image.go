package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"

	"zerebro/internal/enums"
)

// PrepareImageUpload validates raw image bytes for the given kind (product, logo,
// or banner) and derives the object storage key it should be written to. Each kind
// has its own size limit and storage subdirectory, resolved via enums.ImageKindConfigs.
func PrepareImageUpload(orgID int64, data []byte, kind string) (key string, contentType string, err error) {
	cfg, ok := enums.ImageKindConfigs[kind]
	if !ok {
		return "", "", ErrBadInput
	}
	if len(data) == 0 {
		return "", "", ErrImageRequired
	}
	if int64(len(data)) > cfg.MaxBytes {
		switch kind {
		case enums.ImageKindLogo:
			return "", "", ErrLogoImageTooLarge
		case enums.ImageKindBanner:
			return "", "", ErrBannerImageTooLarge
		default:
			return "", "", ErrImageTooLarge
		}
	}

	contentType = http.DetectContentType(data)
	ext, ok := enums.AllowedProductImageTypes[contentType]
	if !ok {
		return "", "", ErrInvalidImageType
	}

	buf := make([]byte, enums.ProductImageTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(buf)
	if cfg.TopLevelPrefix {
		key = fmt.Sprintf("%s/%d/%s%s", cfg.Subdir, orgID, token, ext)
	} else {
		key = fmt.Sprintf("%s/%d/%s/%s%s", enums.ImageKeyPrefix, orgID, cfg.Subdir, token, ext)
	}
	return key, contentType, nil
}
