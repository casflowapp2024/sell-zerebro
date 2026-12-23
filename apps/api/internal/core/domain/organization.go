package domain

import (
	"regexp"
	"strings"
	"time"

	"zerebro/internal/enums"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Organization struct {
	ID               int64
	Slug             string
	Name             string
	BusinessCategory string
	Description      *string
	LogoKey          *string
	Currency         string
	Timezone         string
	IsActive         bool
	CreatedBy        int64
	CreatedAt        time.Time
	UpdatedAt        time.Time

	// Derived / joined fields
	Role            string
	ResolvedLogoURL *string
}

type Organizations []Organization

type OrgMember struct {
	ID        int64
	OrgID     int64
	UserID    int64
	Role      string
	CreatedAt time.Time
}

type CreateOrgInput struct {
	Name             string
	Slug             string
	BusinessCategory string
	Description      *string
	Currency         string
	Timezone         string
	ThemePreset      string
	PrimaryColor     string
	AccentColor      string
}

type UpdateOrgPatch struct {
	Name             *string
	BusinessCategory *string
	Description      *string
	LogoKey          *string
	Currency         *string
	Timezone         *string
}

// ======================== Organization ========================

func (o *Organization) ApplyDefaults() {
	if o.BusinessCategory == "" {
		o.BusinessCategory = enums.CategoryRestaurant
	}
	if o.Currency == "" {
		o.Currency = enums.DefaultCurrency
	}
	if o.Timezone == "" {
		o.Timezone = enums.DefaultTimezone
	}
	o.IsActive = true
}

func (o *Organization) Normalize() {
	o.Name = strings.TrimSpace(o.Name)
	o.Slug = NormalizeSlug(o.Slug)
	o.BusinessCategory = strings.ToLower(strings.TrimSpace(o.BusinessCategory))
	o.Currency = strings.ToUpper(strings.TrimSpace(o.Currency))
	o.Timezone = strings.TrimSpace(o.Timezone)
	if o.Description != nil {
		trimmed := strings.TrimSpace(*o.Description)
		if trimmed == "" {
			o.Description = nil
		} else {
			o.Description = &trimmed
		}
	}
}

func (o Organization) Validate() error {
	if o.Name == "" {
		return ErrOrgNameRequired
	}
	if err := ValidateSlug(o.Slug); err != nil {
		return err
	}
	if _, ok := enums.ValidBusinessCategories[o.BusinessCategory]; !ok {
		return ErrInvalidCategory
	}
	return nil
}

func (o *Organization) ApplyPatch(p UpdateOrgPatch) {
	if p.Name != nil {
		o.Name = strings.TrimSpace(*p.Name)
	}
	if p.BusinessCategory != nil {
		o.BusinessCategory = strings.ToLower(strings.TrimSpace(*p.BusinessCategory))
	}
	if p.Description != nil {
		trimmed := strings.TrimSpace(*p.Description)
		if trimmed == "" {
			o.Description = nil
		} else {
			o.Description = &trimmed
		}
	}
	if p.LogoKey != nil {
		trimmed := strings.TrimSpace(*p.LogoKey)
		if trimmed == "" {
			o.LogoKey = nil
		} else {
			o.LogoKey = &trimmed
		}
	}
	if p.Currency != nil {
		o.Currency = strings.ToUpper(strings.TrimSpace(*p.Currency))
	}
	if p.Timezone != nil {
		o.Timezone = strings.TrimSpace(*p.Timezone)
	}
}

// ======================== Slug helpers ========================

func NormalizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}

func ValidateSlug(slug string) error {
	if len(slug) < enums.MinSlugLength || len(slug) > enums.MaxSlugLength {
		return ErrOrgSlugInvalid
	}
	if !slugPattern.MatchString(slug) {
		return ErrOrgSlugInvalid
	}
	if _, reserved := enums.ReservedSlugs[slug]; reserved {
		return ErrOrgSlugReserved
	}
	return nil
}

func IsAdminRole(role string) bool {
	return role == enums.RoleOwner || role == enums.RoleAdmin
}
