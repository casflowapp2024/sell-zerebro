package domain

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"zerebro/internal/enums"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
var domainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,}$`)
var hhmmPattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type CustomDomain struct {
	ID                int64
	OrgID             int64
	Domain            string
	Status            string
	VerificationToken string
	VerifiedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func NormalizeCustomDomain(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimSuffix(d, "/")
	if idx := strings.Index(d, "/"); idx > 0 {
		d = d[:idx]
	}
	return d
}

func ValidateCustomDomain(domain, rootDomain string) error {
	if !domainPattern.MatchString(domain) {
		return ErrBadInput
	}
	root := strings.ToLower(strings.TrimSpace(rootDomain))
	if root != "" && (domain == root || strings.HasSuffix(domain, "."+root)) {
		return ErrBadInput
	}
	return nil
}

type StorefrontConfig struct {
	OrgID            int64
	ThemePreset      string
	Colors           StorefrontColors
	Typography       StorefrontTypography
	Hero             StorefrontHero
	BusinessHours    []BusinessHour
	FulfillmentModes FulfillmentModes
	PaymentMethods   PaymentMethods
	SocialLinks      SocialLinks
	Layout           StorefrontLayout
	IsPublished      bool
	UpdatedAt        time.Time
}

// LayoutSection is one entry of the storefront's configurable section order: the public
// store renders config.Layout.Sections in this order, skipping any marked not Visible.
type LayoutSection struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
	Size    string `json:"size"`
}

type StorefrontLayout struct {
	Sections []LayoutSection `json:"sections"`
}

// DefaultStorefrontLayout reproduces exactly the section order the storefront rendered
// before layout became configurable, so a store that never touches the editor looks
// unchanged.
func DefaultStorefrontLayout() StorefrontLayout {
	sections := make([]LayoutSection, len(enums.DefaultLayoutOrder))
	for i, id := range enums.DefaultLayoutOrder {
		sections[i] = LayoutSection{ID: id, Visible: true, Size: enums.LayoutSizeNormal}
	}
	return StorefrontLayout{Sections: sections}
}

type StorefrontColors struct {
	Primary string `json:"primary"`
	Accent  string `json:"accent"`
	Bg      string `json:"bg"`
	Surface string `json:"surface"`
	Ink     string `json:"ink"`
}

type StorefrontTypography struct {
	DisplayFont string `json:"display_font"`
	BodyFont    string `json:"body_font"`
}

type StorefrontHero struct {
	Kicker       string `json:"kicker"`
	Headline     string `json:"headline"`
	Subheadline  string `json:"subheadline"`
	BannerKey    string `json:"banner_key,omitempty"`
	DividerStyle string `json:"divider_style"`

	// ResolvedBannerURL is derived at read time from BannerKey and must never be
	// persisted: Hero is JSON-marshaled wholesale into the storefront config's
	// "hero" JSONB column, so without json:"-" this would get written back to
	// storage as a (possibly stale) literal URL instead of staying a live lookup.
	ResolvedBannerURL string `json:"-"`
}

// TimeRange is one open-to-close window within a single business day, expressed in
// 24-hour "HH:MM" local time. CloseTime < OpenTime marks a range that crosses
// midnight (e.g. "18:00" to "02:00" for a bar open past midnight).
type TimeRange struct {
	OpenTime  string `json:"open_time"`
	CloseTime string `json:"close_time"`
}

type BusinessHour struct {
	Weekday string `json:"weekday"`
	IsOpen  bool   `json:"is_open"`
	// OpenTime/CloseTime are kept for backward compatibility with rows stored before
	// split shifts existed. Normalize() keeps them in sync with the first entry of
	// Ranges; new code should read Ranges (via EffectiveRanges) instead.
	OpenTime  string      `json:"open_time"`
	CloseTime string      `json:"close_time"`
	Ranges    []TimeRange `json:"ranges,omitempty"`
}

// EffectiveRanges returns this day's time ranges, synthesizing a single range from the
// legacy OpenTime/CloseTime fields when Ranges is empty. This covers both rows stored
// before split shifts existed and any caller that bypassed Normalize.
func (h BusinessHour) EffectiveRanges() []TimeRange {
	if len(h.Ranges) > 0 {
		return h.Ranges
	}
	if h.OpenTime == "" && h.CloseTime == "" {
		return nil
	}
	return []TimeRange{{OpenTime: h.OpenTime, CloseTime: h.CloseTime}}
}

func parseHHMM(s string) (int, bool) {
	if !hhmmPattern.MatchString(s) {
		return 0, false
	}
	hours := int(s[0]-'0')*10 + int(s[1]-'0')
	minutes := int(s[3]-'0')*10 + int(s[4]-'0')
	return hours*60 + minutes, true
}

// Contains reports whether hhmm falls within this range on the calendar day the range
// starts, handling a range that crosses midnight.
func (r TimeRange) Contains(hhmm string) bool {
	nowMinute, ok := parseHHMM(hhmm)
	if !ok {
		return false
	}
	return r.coversMinute(0, nowMinute)
}

// coversMinute checks nowMinute (0-1439, "today"'s minute of day) against this range
// anchored dayOffset days from today. dayOffset -1 lets a range that started "yesterday"
// and crosses midnight be checked against a minute expressed in today's frame: the
// range's bounds shift back a full day, so only the carried-over tail (today's early
// morning) can still fall inside it.
func (r TimeRange) coversMinute(dayOffset, nowMinute int) bool {
	start, ok1 := parseHHMM(r.OpenTime)
	end, ok2 := parseHHMM(r.CloseTime)
	if !ok1 || !ok2 {
		return false
	}
	if end < start {
		end += 24 * 60
	}
	start += dayOffset * 24 * 60
	end += dayOffset * 24 * 60
	return nowMinute >= start && nowMinute <= end
}

func sortRangesByOpenTime(ranges []TimeRange) []TimeRange {
	out := make([]TimeRange, len(ranges))
	copy(out, ranges)
	sort.Slice(out, func(i, j int) bool {
		oi, _ := parseHHMM(out[i].OpenTime)
		oj, _ := parseHHMM(out[j].OpenTime)
		return oi < oj
	})
	return out
}

func findBusinessHour(hours []BusinessHour, weekday string) (BusinessHour, bool) {
	for _, h := range hours {
		if strings.ToLower(h.Weekday) == weekday {
			return h, true
		}
	}
	return BusinessHour{}, false
}

func resolveLocation(timezone string) *time.Location {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc, err = time.LoadLocation(enums.DefaultTimezone)
		if err != nil {
			return time.UTC
		}
	}
	return loc
}

type FulfillmentModes struct {
	DeliveryEnabled  bool   `json:"delivery_enabled"`
	PickupEnabled    bool   `json:"pickup_enabled"`
	PickupAddress    string `json:"pickup_address,omitempty"`
	DigitalEnabled   bool   `json:"digital_enabled"`
	ScheduledEnabled bool   `json:"scheduled_enabled"`
}

type TransferAccount struct {
	BankName      string `json:"bank_name"`
	AccountType   string `json:"account_type,omitempty"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

type PaymentMethods struct {
	TransferEnabled       bool              `json:"transfer_enabled"`
	TransferRequireProof  bool              `json:"transfer_require_proof"`
	TransferAccounts      []TransferAccount `json:"transfer_accounts"`
	CashEnabled           bool              `json:"cash_enabled"`
	WompiEnabled          bool              `json:"wompi_enabled"`
	WompiPublicKey        string            `json:"wompi_public_key,omitempty"`
	WompiSurchargePercent float64           `json:"wompi_surcharge_percent"`
}

type SocialLinks struct {
	WhatsApp  string `json:"whatsapp,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	TikTok    string `json:"tiktok,omitempty"`
}

var nonDigitPattern = regexp.MustCompile(`[^\d]`)

// Normalize accepts whatever shape an owner pastes — a bare handle, an "@handle", a
// phone number, or a full URL — and stores a canonical URL instead. Pasting "@panaderia"
// into Instagram and having it silently fail to link anywhere is the most likely
// failure mode here, so every non-URL input is turned into a working link.
func (s *SocialLinks) Normalize() {
	s.WhatsApp = normalizeWhatsAppLink(s.WhatsApp)
	s.Instagram = normalizeHandleLink(s.Instagram, "https://instagram.com/")
	s.Facebook = normalizeHandleLink(s.Facebook, "https://facebook.com/")
	s.TikTok = normalizeHandleLink(s.TikTok, "https://www.tiktok.com/@")
}

func normalizeWhatsAppLink(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	digits := nonDigitPattern.ReplaceAllString(raw, "")
	if digits == "" {
		return ""
	}
	return "https://wa.me/" + digits
}

func normalizeHandleLink(raw, baseURL string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	handle := strings.Trim(strings.TrimPrefix(raw, "@"), "/")
	if handle == "" {
		return ""
	}
	return baseURL + handle
}

type PublicStorefront struct {
	Organization  Organization
	Config        StorefrontConfig
	IsOpenNow     bool
	NextOpeningAt *time.Time
}

// MaintenanceInfo is the reduced payload served at GET /public/stores/:slug once the
// owner unpublishes the store: just enough branding to render a maintenance page.
// Catalog, hours, and payment config never leave the server for an unpublished store.
type MaintenanceInfo struct {
	OrganizationName string
	LogoURL          *string
	Colors           StorefrontColors
	SocialLinks      SocialLinks
}

// ======================== Defaults ========================

func DefaultStorefrontConfig(orgID int64, orgName, category string) StorefrontConfig {
	hours := make([]BusinessHour, len(enums.WeekdaysOrder))
	for i, wd := range enums.WeekdaysOrder {
		hours[i] = BusinessHour{
			Weekday:   wd,
			IsOpen:    true,
			OpenTime:  "08:00",
			CloseTime: "20:00",
		}
	}

	isDigital := category == enums.CategoryDigitalGoods

	return StorefrontConfig{
		OrgID:       orgID,
		ThemePreset: enums.ThemePresetArtisan,
		Colors: StorefrontColors{
			Primary: enums.DefaultStorePrimaryColor,
			Accent:  enums.DefaultStoreAccentColor,
			Bg:      enums.DefaultStoreBgColor,
			Surface: enums.DefaultStoreSurfaceColor,
			Ink:     enums.DefaultStoreInkColor,
		},
		Typography: StorefrontTypography{
			DisplayFont: enums.DefaultDisplayFont,
			BodyFont:    enums.DefaultBodyFont,
		},
		Hero: StorefrontHero{
			Kicker:       strings.ToUpper(orgName),
			Headline:     "Haz tu pedido en línea",
			Subheadline:  "Paga con transferencia, efectivo o en línea",
			DividerStyle: enums.HeroDividerWave,
		},
		BusinessHours: hours,
		FulfillmentModes: FulfillmentModes{
			DeliveryEnabled:  !isDigital,
			PickupEnabled:    !isDigital,
			DigitalEnabled:   isDigital,
			ScheduledEnabled: false,
		},
		PaymentMethods: PaymentMethods{
			TransferEnabled:       true,
			TransferRequireProof:  true,
			TransferAccounts:      []TransferAccount{},
			CashEnabled:           !isDigital,
			WompiEnabled:          false,
			WompiSurchargePercent: 0,
		},
		SocialLinks: SocialLinks{},
		Layout:      DefaultStorefrontLayout(),
		IsPublished: true,
	}
}

// ======================== Normalization & Validation ========================

func (c *StorefrontConfig) Normalize() {
	c.ThemePreset = strings.ToLower(strings.TrimSpace(c.ThemePreset))
	if c.ThemePreset == "" {
		c.ThemePreset = enums.ThemePresetArtisan
	}

	c.Colors.Primary = strings.ToUpper(strings.TrimSpace(c.Colors.Primary))
	c.Colors.Accent = strings.ToUpper(strings.TrimSpace(c.Colors.Accent))
	c.Colors.Bg = strings.ToUpper(strings.TrimSpace(c.Colors.Bg))
	c.Colors.Surface = strings.ToUpper(strings.TrimSpace(c.Colors.Surface))
	c.Colors.Ink = strings.ToUpper(strings.TrimSpace(c.Colors.Ink))

	c.Typography.DisplayFont = strings.TrimSpace(c.Typography.DisplayFont)
	if c.Typography.DisplayFont == "" {
		c.Typography.DisplayFont = enums.DefaultDisplayFont
	}
	c.Typography.BodyFont = strings.TrimSpace(c.Typography.BodyFont)
	if c.Typography.BodyFont == "" {
		c.Typography.BodyFont = enums.DefaultBodyFont
	}

	if c.Hero.DividerStyle == "" {
		c.Hero.DividerStyle = enums.HeroDividerWave
	}
	c.Hero.Kicker = strings.TrimSpace(c.Hero.Kicker)
	c.Hero.Headline = strings.TrimSpace(c.Hero.Headline)
	c.Hero.Subheadline = strings.TrimSpace(c.Hero.Subheadline)

	if c.PaymentMethods.TransferAccounts == nil {
		c.PaymentMethods.TransferAccounts = []TransferAccount{}
	}
	if c.BusinessHours == nil {
		c.BusinessHours = []BusinessHour{}
	}
	for i := range c.BusinessHours {
		c.BusinessHours[i].Normalize()
	}

	c.SocialLinks.Normalize()
	c.Layout.Normalize()
}

// Normalize must stay forward-compatible: a future section ID added to
// enums.DefaultLayoutOrder has to roll out to every store that was saved before that
// section existed, with no migration and no action from the owner. It, in order:
//  1. Drops unknown IDs, so an old cached dashboard can't resurrect a removed section.
//  2. Appends, visible, any DefaultLayoutOrder ID missing from the saved layout.
//  3. Drops duplicates, keeping the first occurrence.
//  4. Fills an empty Size with "normal".
//  5. Forces Catalog visible: a store with no product list isn't a store.
func (l *StorefrontLayout) Normalize() {
	seen := make(map[string]struct{}, len(l.Sections))
	kept := make([]LayoutSection, 0, len(l.Sections))
	for _, s := range l.Sections {
		if _, ok := enums.ValidLayoutSectionIDs[s.ID]; !ok {
			continue
		}
		if _, dup := seen[s.ID]; dup {
			continue
		}
		seen[s.ID] = struct{}{}
		if s.Size == "" {
			s.Size = enums.LayoutSizeNormal
		}
		if _, nonHideable := enums.NonHideableLayoutSections[s.ID]; nonHideable {
			s.Visible = true
		}
		kept = append(kept, s)
	}
	for _, id := range enums.DefaultLayoutOrder {
		if _, ok := seen[id]; ok {
			continue
		}
		kept = append(kept, LayoutSection{ID: id, Visible: true, Size: enums.LayoutSizeNormal})
	}
	l.Sections = kept
}

// Normalize keeps the legacy OpenTime/CloseTime fields and the new Ranges field in
// sync in both directions, so older rows (Ranges empty) and the dashboard's new
// split-shift editor (Ranges populated) both resolve to the same effective schedule.
func (h *BusinessHour) Normalize() {
	h.Weekday = strings.ToLower(strings.TrimSpace(h.Weekday))
	h.OpenTime = strings.TrimSpace(h.OpenTime)
	h.CloseTime = strings.TrimSpace(h.CloseTime)
	for i := range h.Ranges {
		h.Ranges[i].OpenTime = strings.TrimSpace(h.Ranges[i].OpenTime)
		h.Ranges[i].CloseTime = strings.TrimSpace(h.Ranges[i].CloseTime)
	}

	if len(h.Ranges) == 0 && (h.OpenTime != "" || h.CloseTime != "") {
		h.Ranges = []TimeRange{{OpenTime: h.OpenTime, CloseTime: h.CloseTime}}
	}
	if len(h.Ranges) > 0 {
		sorted := sortRangesByOpenTime(h.Ranges)
		h.Ranges = sorted
		h.OpenTime = sorted[0].OpenTime
		h.CloseTime = sorted[0].CloseTime
	}
}

func (c StorefrontConfig) Validate() error {
	if _, ok := enums.ValidThemePresets[c.ThemePreset]; !ok {
		return ErrInvalidThemePreset
	}

	colors := []string{c.Colors.Primary, c.Colors.Accent, c.Colors.Bg, c.Colors.Surface, c.Colors.Ink}
	for _, col := range colors {
		if !hexColorPattern.MatchString(col) {
			return ErrInvalidHexColor
		}
	}

	if _, ok := enums.ValidHeroDividers[c.Hero.DividerStyle]; !ok {
		return ErrInvalidHeroDivider
	}

	if c.PaymentMethods.WompiSurchargePercent < 0 || c.PaymentMethods.WompiSurchargePercent > enums.MaxWompiSurchargePercent {
		return ErrInvalidPaymentConfig
	}

	for _, h := range c.BusinessHours {
		if !h.IsOpen {
			continue
		}
		ranges := h.EffectiveRanges()
		if len(ranges) == 0 {
			return ErrInvalidBusinessHours
		}
		for _, r := range ranges {
			if !hhmmPattern.MatchString(r.OpenTime) || !hhmmPattern.MatchString(r.CloseTime) {
				return ErrInvalidBusinessHours
			}
			if r.OpenTime == r.CloseTime {
				return ErrInvalidBusinessHours
			}
		}
	}

	for _, s := range c.Layout.Sections {
		allowed, ok := enums.LayoutSectionAllowedSizes[s.ID]
		if !ok {
			return ErrInvalidLayout
		}
		if _, ok := allowed[s.Size]; !ok {
			return ErrInvalidLayout
		}
	}

	return nil
}

// IsOpenAt evaluates whether the store is open at the given moment in its timezone.
// A day marked closed can still read as open in its early morning hours when the
// previous day's schedule includes an overnight range that has not closed yet (e.g.
// a bar open Friday 18:00 to Saturday 02:00 that is marked closed on Saturday).
func (c StorefrontConfig) IsOpenAt(now time.Time, timezone string) bool {
	if len(c.BusinessHours) == 0 {
		return true
	}

	loc := resolveLocation(timezone)
	local := now.In(loc)
	nowMinute := local.Hour()*60 + local.Minute()

	todayWeekday := strings.ToLower(local.Weekday().String())
	yesterdayWeekday := strings.ToLower(local.AddDate(0, 0, -1).Weekday().String())

	if yesterday, ok := findBusinessHour(c.BusinessHours, yesterdayWeekday); ok && yesterday.IsOpen {
		for _, r := range yesterday.EffectiveRanges() {
			if r.coversMinute(-1, nowMinute) {
				return true
			}
		}
	}

	today, ok := findBusinessHour(c.BusinessHours, todayWeekday)
	if !ok {
		return true
	}
	if !today.IsOpen {
		return false
	}
	for _, r := range today.EffectiveRanges() {
		if r.coversMinute(0, nowMinute) {
			return true
		}
	}
	return false
}

// NextOpeningAt returns the next instant this storefront opens, scanning forward up to
// seven days in the store's own timezone. It returns the current moment if the store is
// already open, and nil if no configured day is ever open (so a caller never loops or
// promises a reopening that will never happen).
func (c StorefrontConfig) NextOpeningAt(now time.Time, timezone string) *time.Time {
	if len(c.BusinessHours) == 0 {
		return nil
	}

	loc := resolveLocation(timezone)
	local := now.In(loc)

	if c.IsOpenAt(now, timezone) {
		t := local
		return &t
	}

	for dayOffset := 0; dayOffset <= 7; dayOffset++ {
		day := local.AddDate(0, 0, dayOffset)
		weekday := strings.ToLower(day.Weekday().String())
		hour, found := findBusinessHour(c.BusinessHours, weekday)
		if !found || !hour.IsOpen {
			continue
		}
		dayMidnight := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		for _, r := range sortRangesByOpenTime(hour.EffectiveRanges()) {
			openMinute, ok := parseHHMM(r.OpenTime)
			if !ok {
				continue
			}
			openingInstant := dayMidnight.Add(time.Duration(openMinute) * time.Minute)
			if openingInstant.After(local) {
				return &openingInstant
			}
		}
	}
	return nil
}

// ValidateScheduledFor checks that `when` is a valid moment to schedule an order for:
// strictly in the future with enough lead time to prepare it, and inside one of the
// store's open ranges on that calendar day (including the overnight carryover from the
// previous day, same as IsOpenAt).
func (c StorefrontConfig) ValidateScheduledFor(when, now time.Time, timezone string) error {
	if !when.After(now.Add(enums.MinScheduleLeadMinutes * time.Minute)) {
		return ErrScheduleInPast
	}
	if len(c.BusinessHours) == 0 {
		return nil
	}

	loc := resolveLocation(timezone)
	local := when.In(loc)
	minute := local.Hour()*60 + local.Minute()
	weekday := strings.ToLower(local.Weekday().String())
	yesterdayWeekday := strings.ToLower(local.AddDate(0, 0, -1).Weekday().String())

	if yesterday, ok := findBusinessHour(c.BusinessHours, yesterdayWeekday); ok && yesterday.IsOpen {
		for _, r := range yesterday.EffectiveRanges() {
			if r.coversMinute(-1, minute) {
				return nil
			}
		}
	}

	today, found := findBusinessHour(c.BusinessHours, weekday)
	if !found || !today.IsOpen {
		return ErrScheduleOutsideHours
	}
	for _, r := range today.EffectiveRanges() {
		if r.coversMinute(0, minute) {
			return nil
		}
	}
	return ErrScheduleOutsideHours
}
