package domain

import (
	"strings"
	"testing"

	"zerebro/internal/enums"
)

func TestWhatsAppRuleEngineZeroCostAndAIFallback(t *testing.T) {
	ch := WhatsAppChannel{
		IsActive:          true,
		Mode:              enums.WAModeHybrid,
		WelcomeMessage:    "¡Hola!",
		OutOfHoursMessage: "Estamos cerrados.",
	}
	rules := WAAutomationRules{
		{
			Name:         "Menú rápido",
			TriggerType:  enums.WATriggerKeyword,
			TriggerValue: "menu, carta, catalogo",
			ResponseType: enums.WAResponseStorefront,
			ResponseText: "Aquí tienes nuestro menú en línea:",
			IsActive:     true,
		},
		{
			Name:         "Asesor",
			TriggerType:  enums.WATriggerKeyword,
			TriggerValue: "humano, asesor",
			ResponseType: enums.WAResponseHandoffHuman,
			ResponseText: "Te paso con un asesor en un momento.",
			IsActive:     true,
		},
	}

	// 1. Out of hours bypasses LLM completely
	ev := EvaluateInbound(ch, Conversation{}, rules, "https://pan.zerebro.com", false, false, "hola")
	if !ev.ShouldReply || ev.ForwardToAI || ev.ReplyText != "Estamos cerrados." {
		t.Fatalf("expected out-of-hours deterministic reply, got %+v", ev)
	}

	// 2. Keyword "menú" (with accent) matches storefront rule without calling AI
	ev = EvaluateInbound(ch, Conversation{}, rules, "https://pan.zerebro.com", false, true, "Me pasas el menú porfa")
	if !ev.ShouldReply || ev.ForwardToAI || !strings.Contains(ev.ReplyText, "https://pan.zerebro.com") {
		t.Fatalf("expected storefront rule match, got %+v", ev)
	}

	// 3. Human takeover silences bot completely
	ev = EvaluateInbound(ch, Conversation{IsHumanTakeover: true}, rules, "https://pan.zerebro.com", false, true, "menú")
	if ev.ShouldReply || ev.ForwardToAI {
		t.Fatalf("expected silence during human takeover, got %+v", ev)
	}

	// 4. Unmatched question in hybrid mode forwards to AI agent
	ev = EvaluateInbound(ch, Conversation{}, rules, "https://pan.zerebro.com", false, true, "¿El pan de queso tiene gluten?")
	if !ev.ForwardToAI {
		t.Fatalf("expected AI forwarding in hybrid mode, got %+v", ev)
	}
}
