package enums

const (
	ImageKindProduct      = "product"
	ImageKindLogo         = "logo"
	ImageKindBanner       = "banner"
	ImageKindPaymentProof = "payment_proof"

	ImageKeyPrefix     = ProductImageKeyPrefix
	LogoImageSubdir    = "logos"
	BannerImageSubdir  = "banners"
	PaymentProofSubdir = "payment-proofs"

	MaxLogoImageBytes         = 2 * 1024 * 1024
	MaxBannerImageBytes       = 8 * 1024 * 1024
	MaxPaymentProofImageBytes = 5 * 1024 * 1024

	FormFieldImage             = FormFieldProductImage
	ImageCacheControlImmutable = "public, max-age=31536000, immutable"
)

type ImageKindConfig struct {
	Subdir         string
	MaxBytes       int64
	TopLevelPrefix bool
}

var ImageKindConfigs = map[string]ImageKindConfig{
	ImageKindProduct:      {Subdir: ProductImageSubdir, MaxBytes: MaxProductImageBytes},
	ImageKindLogo:         {Subdir: LogoImageSubdir, MaxBytes: MaxLogoImageBytes},
	ImageKindBanner:       {Subdir: BannerImageSubdir, MaxBytes: MaxBannerImageBytes},
	ImageKindPaymentProof: {Subdir: PaymentProofSubdir, MaxBytes: MaxPaymentProofImageBytes, TopLevelPrefix: true},
}
