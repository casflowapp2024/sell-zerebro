package domain

import "testing"

func TestOrganizationApplyPatchLogoKey(t *testing.T) {
	org := Organization{Name: "Mi Tienda"}

	key := "  orgs/1/logos/abc.png  "
	org.ApplyPatch(UpdateOrgPatch{LogoKey: &key})
	if org.LogoKey == nil || *org.LogoKey != "orgs/1/logos/abc.png" {
		t.Fatalf("expected trimmed logo key, got %v", org.LogoKey)
	}

	empty := "   "
	org.ApplyPatch(UpdateOrgPatch{LogoKey: &empty})
	if org.LogoKey != nil {
		t.Fatalf("expected nil logo key when cleared, got %q", *org.LogoKey)
	}
}
