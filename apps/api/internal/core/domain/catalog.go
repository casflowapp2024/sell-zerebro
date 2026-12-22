package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"zerebro/internal/enums"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type ProductCategory struct {
	ID          int64
	OrgID       int64
	Name        string
	Description *string
	Position    int
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProductCategories []ProductCategory

type Product struct {
	ID           int64
	OrgID        int64
	CategoryID   *int64
	Slug         string
	Name         string
	Description  *string
	ImageKey     *string
	ProductType  string
	DigitalAsset DigitalAsset
	IsActive     bool
	IsFeatured   bool
	IsSplittable bool
	Tags         []string
	Promotion    ProductPromotion
	Position     int
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// Hydrated / derived fields
	CategoryName     string
	ResolvedImageURL *string
	Variants         ProductVariants
	ModifierGroups   ModifierGroups
}

type Products []Product

type UploadedMedia struct {
	ImageKey string
	ImageURL string
}

type DigitalAsset struct {
	DownloadURL          string `json:"download_url,omitempty"`
	DeliveryInstructions string `json:"delivery_instructions,omitempty"`
	AutoDeliverOnPaid    bool   `json:"auto_deliver_on_paid"`
}

type ProductPromotion struct {
	Enabled       bool     `json:"enabled"`
	DiscountType  string   `json:"discount_type,omitempty"`
	DiscountValue float64  `json:"discount_value,omitempty"`
	ScheduleType  string   `json:"schedule_type,omitempty"`
	Days          []string `json:"days,omitempty"`
	Months        []int    `json:"months,omitempty"`
}

type ProductVariant struct {
	ID            int64
	ProductID     int64
	OrgID         int64
	SKU           *string
	Label         string
	Attributes    map[string]string
	Price         float64
	OriginalPrice *float64
	ImageKey      *string
	IsActive      bool
	Position      int

	// Stock (1:1 variant_stock)
	Stock VariantStock

	// Hydrated / derived fields (not persisted): the price after the parent
	// product's promotion, and its badge label, both resolved as of "now" in the
	// store's timezone. Nil/empty when there is no active promotion — callers must
	// not treat a missing value as a zero discount.
	ResolvedEffectivePrice *float64
	ResolvedPromoLabel     string
}

type ProductVariants []ProductVariant

type VariantStock struct {
	VariantID         int64
	OrgID             int64
	Quantity          int
	Reserved          int
	LowStockThreshold int
	TrackInventory    bool
}

type ModifierGroup struct {
	ID         int64
	ProductID  int64
	OrgID      int64
	Name       string
	MinSelect  int
	MaxSelect  int
	IsRequired bool
	Position   int
	Modifiers  []Modifier
}

type ModifierGroups []ModifierGroup

type Modifier struct {
	ID         int64
	GroupID    int64
	OrgID      int64
	Name       string
	PriceDelta float64
	IsActive   bool
	Position   int
}

type ProductFilters struct {
	CategoryID   *int64
	Search       string
	ActiveOnly   bool
	FeaturedOnly bool
}

// ======================== Category ========================

func (c *ProductCategory) Normalize() {
	c.Name = strings.TrimSpace(c.Name)
	if c.Description != nil {
		t := strings.TrimSpace(*c.Description)
		if t == "" {
			c.Description = nil
		} else {
			c.Description = &t
		}
	}
}

func (c ProductCategory) Validate() error {
	if c.Name == "" {
		return ErrCategoryNameRequired
	}
	return nil
}

// ======================== Product ========================

func (p *Product) Normalize() {
	p.Name = strings.TrimSpace(p.Name)
	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = SlugifyText(p.Name)
	} else {
		p.Slug = SlugifyText(p.Slug)
	}

	p.ProductType = strings.ToLower(strings.TrimSpace(p.ProductType))
	if p.ProductType == "" {
		p.ProductType = enums.ProductTypePhysical
	}

	if p.Description != nil {
		t := strings.TrimSpace(*p.Description)
		if t == "" {
			p.Description = nil
		} else {
			p.Description = &t
		}
	}

	if p.ImageKey != nil {
		k := strings.TrimSpace(*p.ImageKey)
		if k == "" {
			p.ImageKey = nil
		} else {
			p.ImageKey = &k
		}
	}

	if p.Tags == nil {
		p.Tags = []string{}
	}

	p.Promotion.Normalize()
	p.Variants.Normalize()
	p.ModifierGroups.Normalize()
}

func (p Product) Validate() error {
	if p.Name == "" {
		return ErrProductNameRequired
	}
	if _, ok := enums.ValidProductTypes[p.ProductType]; !ok {
		return ErrInvalidProductType
	}
	if len(p.Variants) == 0 {
		return ErrProductVariantsEmpty
	}
	if err := p.Variants.Validate(); err != nil {
		return err
	}
	if err := p.Promotion.Validate(); err != nil {
		return err
	}
	return p.ModifierGroups.Validate()
}

// ======================== Promotion ========================

func (pr *ProductPromotion) Normalize() {
	pr.DiscountType = strings.ToLower(strings.TrimSpace(pr.DiscountType))
	pr.ScheduleType = strings.ToLower(strings.TrimSpace(pr.ScheduleType))
	if pr.Enabled && pr.ScheduleType == "" {
		pr.ScheduleType = enums.PromoSchedulePermanent
	}
	if pr.Days == nil {
		pr.Days = []string{}
	}
	if pr.Months == nil {
		pr.Months = []int{}
	}
}

func (pr ProductPromotion) Validate() error {
	if !pr.Enabled {
		return nil
	}
	if _, ok := enums.ValidPromoDiscountTypes[pr.DiscountType]; !ok {
		return ErrInvalidPromotion
	}
	if pr.DiscountValue <= 0 {
		return ErrInvalidPromotion
	}
	if pr.DiscountType == enums.PromoDiscountPercentage && pr.DiscountValue > enums.MaxPromoPercentage {
		return ErrInvalidPromotion
	}
	if _, ok := enums.ValidPromoScheduleTypes[pr.ScheduleType]; !ok {
		return ErrInvalidPromotion
	}
	return nil
}

func (pr ProductPromotion) IsActiveAt(now time.Time, timezone string) bool {
	if !pr.Enabled {
		return false
	}
	if pr.ScheduleType == enums.PromoSchedulePermanent {
		return true
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)

	if len(pr.Months) > 0 {
		matchedMonth := false
		for _, m := range pr.Months {
			if int(local.Month()) == m {
				matchedMonth = true
				break
			}
		}
		if !matchedMonth {
			return false
		}
	}

	if len(pr.Days) > 0 {
		wd := strings.ToLower(local.Weekday().String())
		matchedDay := false
		for _, d := range pr.Days {
			if strings.ToLower(d) == wd {
				matchedDay = true
				break
			}
		}
		if !matchedDay {
			return false
		}
	}
	return true
}

func (pr ProductPromotion) ApplyTo(basePrice float64, now time.Time, timezone string) float64 {
	if !pr.IsActiveAt(now, timezone) {
		return basePrice
	}
	var discounted float64
	if pr.DiscountType == enums.PromoDiscountPercentage {
		discounted = basePrice * (1 - pr.DiscountValue/100.0)
	} else {
		discounted = basePrice - pr.DiscountValue
	}
	if discounted < 0 {
		return 0
	}
	return math.Round(discounted*100) / 100
}

// Label returns a short badge for this promotion, e.g. "-20%" or "-$3.000", suitable
// to show next to a struck-through price in the dashboard or storefront. Empty when
// the promotion is disabled OR simply not active right now (e.g. a Monday-only promo
// viewed on a Tuesday) — callers should treat "" as "don't render a badge", mirroring
// exactly when ApplyTo would leave the price unchanged.
func (pr ProductPromotion) Label(now time.Time, timezone string) string {
	if !pr.IsActiveAt(now, timezone) {
		return ""
	}
	if pr.DiscountType == enums.PromoDiscountPercentage {
		return fmt.Sprintf("-%s%%", strconv.FormatFloat(pr.DiscountValue, 'f', -1, 64))
	}
	return fmt.Sprintf("-$%s", formatColombianPesos(pr.DiscountValue))
}

// formatColombianPesos renders a whole-peso amount with the "." thousands separator
// used throughout Colombian pricing (e.g. 3000 -> "3.000"). Pesos have no subunit in
// everyday use, so this rounds rather than carrying cents.
func formatColombianPesos(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// ======================== Variants & Stock ========================

func (vs ProductVariants) Normalize() {
	for i := range vs {
		vs[i].Label = strings.TrimSpace(vs[i].Label)
		if vs[i].Label == "" {
			vs[i].Label = enums.DefaultVariantLabel
		}
		if vs[i].Attributes == nil {
			vs[i].Attributes = map[string]string{}
		}
		if vs[i].SKU != nil {
			s := strings.TrimSpace(*vs[i].SKU)
			if s == "" {
				vs[i].SKU = nil
			} else {
				vs[i].SKU = &s
			}
		}
		if vs[i].Stock.LowStockThreshold <= 0 {
			vs[i].Stock.LowStockThreshold = enums.DefaultLowStockThreshold
		}
	}
}

func (vs ProductVariants) Validate() error {
	for _, v := range vs {
		if v.Price < 0 {
			return ErrInvalidVariantPrice
		}
	}
	return nil
}

func (s VariantStock) Available() int {
	if !s.TrackInventory {
		return math.MaxInt32
	}
	avail := s.Quantity - s.Reserved
	if avail < 0 {
		return 0
	}
	return avail
}

// ActiveOnly keeps only the variants a merchant has not turned off. This is distinct
// from running out of stock: a variant with TrackInventory and zero Available() stays
// visible to customers as "sold out", while an inactive variant is a hard kill switch
// the merchant flipped and must disappear entirely from public reads.
func (vs ProductVariants) ActiveOnly() ProductVariants {
	out := make(ProductVariants, 0, len(vs))
	for _, v := range vs {
		if v.IsActive {
			out = append(out, v)
		}
	}
	return out
}

// WithActiveVariantsOnly returns a copy of p whose Variants have been filtered to the
// ones the merchant has not turned off. Used on the public read paths only: the admin
// catalog list must keep showing inactive variants so the merchant can re-enable them.
func (p Product) WithActiveVariantsOnly() Product {
	p.Variants = p.Variants.ActiveOnly()
	return p
}

// WithResolvedPromotion sets ResolvedEffectivePrice and ResolvedPromoLabel on every
// variant based on this product's promotion, evaluated at `now` in `timezone`. Used on
// public read paths so the storefront and the WhatsApp agent's catalog tool always
// show the same discounted price BuildOrderQuote would actually charge — the fields
// are display-only, never an input to pricing.
func (p Product) WithResolvedPromotion(now time.Time, timezone string) Product {
	if !p.Promotion.IsActiveAt(now, timezone) {
		return p
	}
	label := p.Promotion.Label(now, timezone)
	variants := make(ProductVariants, len(p.Variants))
	for i, v := range p.Variants {
		effective := p.Promotion.ApplyTo(v.Price, now, timezone)
		v.ResolvedEffectivePrice = &effective
		v.ResolvedPromoLabel = label
		variants[i] = v
	}
	p.Variants = variants
	return p
}

// WithActiveVariantsOnly filters every product's variants to the active ones, then
// drops any product left with nothing sellable. A product with every variant turned
// off has nothing left to show or order, so it is excluded entirely rather than shown
// empty.
func (ps Products) WithActiveVariantsOnly() Products {
	out := make(Products, 0, len(ps))
	for _, p := range ps {
		withActive := p.WithActiveVariantsOnly()
		if len(withActive.Variants) == 0 {
			continue
		}
		out = append(out, withActive)
	}
	return out
}

// ======================== Modifier Groups ========================

func (gs ModifierGroups) Normalize() {
	for i := range gs {
		gs[i].Name = strings.TrimSpace(gs[i].Name)
		if gs[i].MaxSelect <= 0 {
			gs[i].MaxSelect = 1
		}
		if gs[i].IsRequired && gs[i].MinSelect == 0 {
			gs[i].MinSelect = 1
		}
		for j := range gs[i].Modifiers {
			gs[i].Modifiers[j].Name = strings.TrimSpace(gs[i].Modifiers[j].Name)
		}
	}
}

func (gs ModifierGroups) Validate() error {
	for _, g := range gs {
		if g.Name == "" || g.MaxSelect < 1 || g.MinSelect < 0 || g.MinSelect > g.MaxSelect {
			return ErrInvalidModifierGroup
		}
		for _, m := range g.Modifiers {
			if m.Name == "" {
				return ErrInvalidModifierGroup
			}
		}
	}
	return nil
}

type resolvedModifier struct {
	group    ModifierGroup
	modifier Modifier
}

// ResolveSelection looks up every selected modifier against this product's real modifier
// groups and returns the selections with their price and labels replaced by the
// authoritative catalog data. It never trusts PriceDelta, Name, or GroupName coming from the
// client: a selection whose ModifierID does not belong to this product, or that points at an
// inactive modifier, is rejected outright rather than silently dropped or priced as given.
func (gs ModifierGroups) ResolveSelection(selected []SelectedModifier) ([]SelectedModifier, error) {
	byID := make(map[int64]resolvedModifier)
	for _, g := range gs {
		for _, m := range g.Modifiers {
			byID[m.ID] = resolvedModifier{group: g, modifier: m}
		}
	}

	resolved := make([]SelectedModifier, 0, len(selected))
	for _, sel := range selected {
		rm, ok := byID[sel.ModifierID]
		if !ok || !rm.modifier.IsActive {
			return nil, ErrInvalidModifierSelection
		}
		resolved = append(resolved, SelectedModifier{
			ModifierID: rm.modifier.ID,
			GroupName:  rm.group.Name,
			Name:       rm.modifier.Name,
			PriceDelta: rm.modifier.PriceDelta,
		})
	}
	return resolved, nil
}

// ValidateSelection enforces each group's MinSelect, MaxSelect, and IsRequired constraints
// against an already-resolved selection (see ResolveSelection). It must run after
// ResolveSelection, because it trusts ModifierID to identify which group a selection belongs
// to.
func (gs ModifierGroups) ValidateSelection(selected []SelectedModifier) error {
	modifierToGroup := make(map[int64]int64)
	for _, g := range gs {
		for _, m := range g.Modifiers {
			modifierToGroup[m.ID] = g.ID
		}
	}

	countByGroup := make(map[int64]int)
	for _, sel := range selected {
		if groupID, ok := modifierToGroup[sel.ModifierID]; ok {
			countByGroup[groupID]++
		}
	}

	for _, g := range gs {
		count := countByGroup[g.ID]
		if g.IsRequired && count == 0 {
			return ErrModifierGroupRequired
		}
		if count < g.MinSelect || count > g.MaxSelect {
			return ErrModifierSelectionOutOfRange
		}
	}
	return nil
}

func PrepareProductImageUpload(orgID int64, data []byte) (string, string, error) {
	return PrepareImageUpload(orgID, data, enums.ImageKindProduct)
}

// ======================== Text / Slug helpers ========================

func StripAccents(raw string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	res, _, err := transform.String(t, raw)
	if err != nil {
		return raw
	}
	return res
}

func SlugifyText(raw string) string {
	clean := strings.ToLower(StripAccents(strings.TrimSpace(raw)))
	var b strings.Builder
	lastDash := false
	for _, r := range clean {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
