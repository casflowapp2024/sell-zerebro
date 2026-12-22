package sheets

import "testing"

func TestIsTrustedSheetHostAllowsGoogleHosts(t *testing.T) {
	cases := []string{
		"docs.google.com",
		"DOCS.GOOGLE.COM",
		"googleusercontent.com",
		// The actual host observed in a real export redirect (confirmed by hitting
		// the live endpoint), not a guess — Google names these dynamically per request.
		"doc-08-4o-sheets.googleusercontent.com",
		"lh3.googleusercontent.com",
	}
	for _, host := range cases {
		if !isTrustedSheetHost(host) {
			t.Fatalf("expected %q to be trusted", host)
		}
	}
}

func TestIsTrustedSheetHostRejectsUntrustedHosts(t *testing.T) {
	cases := []string{
		"evil.com",
		"169.254.169.254",
		"zerebro-db",
		"docs.google.com.evil.com",
		// Must not match as a substring/prefix trick around the trusted suffix.
		"googleusercontent.com.evil.com",
		"evilgoogleusercontent.com",
	}
	for _, host := range cases {
		if isTrustedSheetHost(host) {
			t.Fatalf("expected %q to be untrusted", host)
		}
	}
}
