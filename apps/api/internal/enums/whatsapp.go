package enums

const (
	WAModeOff       = "off"
	WAModeRulesOnly = "rules_only"
	WAModeHybrid    = "hybrid"
	WAModeFullAI    = "full_ai"

	WATriggerFirstMessage = "first_message"
	WATriggerKeyword      = "keyword"

	WAResponseText         = "text"
	WAResponseStorefront   = "storefront_cta"
	WAResponseHandoffHuman = "handoff_human"

	MsgDirectionInbound  = "inbound"
	MsgDirectionOutbound = "outbound"

	MsgSenderCustomer = "customer"
	MsgSenderRule     = "rule"
	MsgSenderAI       = "ai"
	MsgSenderHuman    = "human"

	MetaGraphAPIBaseURL = "https://graph.facebook.com/v21.0"
	MetaSignatureHeader = "X-Hub-Signature-256"
)

var ValidWAModes = map[string]struct{}{
	WAModeOff:       {},
	WAModeRulesOnly: {},
	WAModeHybrid:    {},
	WAModeFullAI:    {},
}

var ValidWATriggers = map[string]struct{}{
	WATriggerFirstMessage: {},
	WATriggerKeyword:      {},
}

var ValidWAResponseTypes = map[string]struct{}{
	WAResponseText:         {},
	WAResponseStorefront:   {},
	WAResponseHandoffHuman: {},
}
