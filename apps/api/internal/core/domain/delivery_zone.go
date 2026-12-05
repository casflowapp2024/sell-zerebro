package domain

import (
	"strings"
	"time"

	"zerebro/internal/enums"
)

type DeliveryZone struct {
	ID                    int64
	OrgID                 int64
	Name                  string
	Cost                  float64
	MinOrderAmount        *float64
	FreeShippingThreshold *float64
	EstimatedMinutes      *int
	IsActive              bool
	Position              int
	Aliases               []string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type DeliveryZones []DeliveryZone

func (z *DeliveryZone) Normalize() {
	z.Name = strings.TrimSpace(z.Name)
	cleaned := make([]string, 0, len(z.Aliases))
	seen := make(map[string]struct{}, len(z.Aliases))
	for _, a := range z.Aliases {
		trimmed := strings.TrimSpace(a)
		if trimmed == "" {
			continue
		}
		key := normalizeZoneToken(trimmed)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, trimmed)
	}
	z.Aliases = cleaned
}

func (z DeliveryZone) Validate() error {
	if z.Name == "" {
		return ErrDeliveryZoneNameEmpty
	}
	if z.Cost < 0 {
		return ErrInvalidDeliveryCost
	}
	return nil
}

func (z DeliveryZone) ShippingCostFor(subtotal float64) float64 {
	if z.FreeShippingThreshold != nil && subtotal >= *z.FreeShippingThreshold {
		return 0
	}
	return z.Cost
}

// MatchByName matches a customer neighborhood input against zone names and aliases,
// ignoring accents, casing, and common Spanish location stopwords ("barrio", "sector", "el", etc.).
func (zs DeliveryZones) MatchByName(query string) (*DeliveryZone, bool) {
	qNorm := normalizeZoneToken(query)
	if qNorm == "" {
		return nil, false
	}

	// Pass 1: exact normalized match
	for i := range zs {
		if !zs[i].IsActive {
			continue
		}
		if normalizeZoneToken(zs[i].Name) == qNorm {
			return &zs[i], true
		}
		for _, alias := range zs[i].Aliases {
			if normalizeZoneToken(alias) == qNorm {
				return &zs[i], true
			}
		}
	}

	// Pass 2: substring containment match
	for i := range zs {
		if !zs[i].IsActive {
			continue
		}
		zNorm := normalizeZoneToken(zs[i].Name)
		if zNorm != "" && (strings.Contains(qNorm, zNorm) || strings.Contains(zNorm, qNorm)) {
			return &zs[i], true
		}
		for _, alias := range zs[i].Aliases {
			aNorm := normalizeZoneToken(alias)
			if aNorm != "" && (strings.Contains(qNorm, aNorm) || strings.Contains(aNorm, qNorm)) {
				return &zs[i], true
			}
		}
	}

	return nil, false
}

func normalizeZoneToken(raw string) string {
	clean := strings.ToLower(StripAccents(strings.TrimSpace(raw)))
	fields := strings.FieldsFunc(clean, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})
	kept := make([]string, 0, len(fields))
	for _, f := range fields {
		if _, stop := enums.BarrioStopwords[f]; stop {
			continue
		}
		kept = append(kept, f)
	}
	return strings.Join(kept, " ")
}
