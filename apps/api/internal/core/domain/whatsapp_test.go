package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"zerebro/internal/enums"
)

func TestNormalizePhoneE164(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"+57 300 123-4567", "573001234567"},
		{"573001234567", "573001234567"},
		{" (300) 123 4567 ", "3001234567"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := NormalizePhoneE164(tc.in); got != tc.want {
			t.Errorf("NormalizePhoneE164(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestConversation_SessionWindow24h(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	within := now.Add(-23*time.Hour - 59*time.Minute)
	cOpen := Conversation{LastInboundAt: &within}
	if !cOpen.IsSessionWindowOpen(now) {
		t.Fatal("expected 23h59m window to be open")
	}
	if err := cOpen.CanSendFreeform(now); err != nil {
		t.Fatalf("expected CanSendFreeform nil, got %v", err)
	}

	expired := now.Add(-24*time.Hour - 1*time.Minute)
	cClosed := Conversation{LastInboundAt: &expired}
	if cClosed.IsSessionWindowOpen(now) {
		t.Fatal("expected 24h01m window to be closed")
	}
	if err := cClosed.CanSendFreeform(now); !errors.Is(err, ErrSessionWindowClosed) {
		t.Fatalf("expected ErrSessionWindowClosed, got %v", err)
	}

	cNil := Conversation{}
	if err := cNil.CanSendFreeform(now); !errors.Is(err, ErrSessionWindowClosed) {
		t.Fatalf("expected ErrSessionWindowClosed for nil LastInboundAt, got %v", err)
	}
}

func TestVerifyMetaSignature(t *testing.T) {
	secret := "my-meta-app-secret"
	body := []byte(`{"object":"whatsapp_business_account","entry":[]}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	validHeader := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !VerifyMetaSignature(body, validHeader, secret) {
		t.Fatal("expected valid signature to pass")
	}
	if VerifyMetaSignature(body, "sha256=deadbeef", secret) {
		t.Fatal("expected tampered signature to fail")
	}
	if VerifyMetaSignature(body, "", secret) {
		t.Fatal("expected missing signature to fail when secret is set")
	}
	if !VerifyMetaSignature(body, "", "") {
		t.Fatal("expected empty secret (dev mode) to bypass signature check")
	}
}

func TestValidateMediaUpload(t *testing.T) {
	msgType, ext, err := ValidateMediaUpload("comprobante.png", "image/png", 1024)
	if err != nil || msgType != enums.MsgTypeImage || ext != ".png" {
		t.Fatalf("unexpected result: type=%q ext=%q err=%v", msgType, ext, err)
	}

	_, _, err = ValidateMediaUpload("big.jpg", "image/jpeg", enums.MaxInboxImageBytes+1)
	if !errors.Is(err, ErrMediaTooLarge) {
		t.Fatalf("expected ErrMediaTooLarge, got %v", err)
	}

	_, _, err = ValidateMediaUpload("malware.exe", "application/x-msdownload", 100)
	if !errors.Is(err, ErrUnsupportedMediaType) {
		t.Fatalf("expected ErrUnsupportedMediaType, got %v", err)
	}
}

func TestMaskAccessToken(t *testing.T) {
	if got := MaskAccessToken("EAAJ1234567890ABCD"); got != "••••••••ABCD" {
		t.Fatalf("unexpected masked token: %q", got)
	}
	if got := MaskAccessToken(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestEvaluateInbound_RulesAndModes(t *testing.T) {
	ch := WhatsAppChannel{
		IsActive:       true,
		Mode:           enums.WAModeHybrid,
		WelcomeMessage: "Bienvenido",
	}
	conv := Conversation{IsHumanTakeover: false}
	rules := WAAutomationRules{
		{
			Name:         "Menú",
			TriggerType:  enums.WATriggerKeyword,
			TriggerValue: "menu, carta",
			ResponseType: enums.WAResponseStorefront,
			ResponseText: "Aquí está el menú:",
			IsActive:     true,
		},
	}

	eval := EvaluateInbound(ch, conv, rules, "https://tienda.zerebro.app", false, true, "hola quiero ver el menú")
	if !eval.ShouldReply || !eval.IncludeStoreURL || eval.ForwardToAI {
		t.Fatalf("expected keyword rule match, got %+v", eval)
	}

	evalAI := EvaluateInbound(ch, conv, rules, "https://tienda.zerebro.app", false, true, "tienen hamburguesa vegana?")
	if evalAI.ShouldReply || !evalAI.ForwardToAI {
		t.Fatalf("expected forward to AI in hybrid mode, got %+v", evalAI)
	}

	conv.IsHumanTakeover = true
	evalHuman := EvaluateInbound(ch, conv, rules, "https://tienda.zerebro.app", false, true, "menu")
	if evalHuman.ShouldReply || evalHuman.ForwardToAI {
		t.Fatalf("expected silence during human takeover, got %+v", evalHuman)
	}
}

func TestResolveStorePublicURL(t *testing.T) {
	gotDefault := ResolveStorePublicURL("patt-industries", "zerebro.app", nil)
	if gotDefault != "https://zerebro.app/store/patt-industries" {
		t.Fatalf("expected path URL, got %q", gotDefault)
	}

	gotCustom := ResolveStorePublicURL("patt-industries", "zerebro.app", []CustomDomain{
		{Domain: "pending.example.com", Status: enums.DomainStatusPendingDNS},
		{Domain: "www.pattindustries.com", Status: enums.DomainStatusActive},
	})
	if gotCustom != "https://www.pattindustries.com" {
		t.Fatalf("expected active custom domain, got %q", gotCustom)
	}
}

func TestMessages_CombineInboundBodies(t *testing.T) {
	msgs := Messages{
		{Direction: enums.MsgDirectionInbound, Body: "Hola"},
		{Direction: enums.MsgDirectionInbound, Body: "Quiero 2 pizzas"},
		{Direction: enums.MsgDirectionOutbound, Body: "Ignored"},
	}
	if got := msgs.CombineInboundBodies(); got != "Hola\nQuiero 2 pizzas" {
		t.Fatalf("unexpected combined body: %q", got)
	}
}
