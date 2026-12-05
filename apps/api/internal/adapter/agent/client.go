package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"zerebro/internal/adapter/config"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"
)

type HTTPClient struct {
	baseURL    string
	secret     string
	httpClient *http.Client
}

func NewHTTPClient(cfg *config.Agent) *HTTPClient {
	return &HTTPClient{
		baseURL:    cfg.ServiceURL,
		secret:     cfg.InternalSecret,
		httpClient: &http.Client{Timeout: 45 * time.Second},
	}
}

type chatRequest struct {
	OrgID          int64  `json:"org_id"`
	ConversationID int64  `json:"conversation_id"`
	CustomerPhone  string `json:"customer_phone"`
	CustomerName   string `json:"customer_name"`
	StoreSlug      string `json:"store_slug"`
	StoreURL       string `json:"store_url"`
	Mode           string `json:"mode"`
	Message        string `json:"message"`
}

type chatResponse struct {
	Reply          string `json:"reply"`
	HandoffToHuman bool   `json:"handoff_to_human"`
}

func (c *HTTPClient) Chat(ctx context.Context, req domain.AgentChatRequest) (*domain.AgentChatResponse, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("agent client: AGENT_SERVICE_URL not configured")
	}

	raw, err := json.Marshal(chatRequest{
		OrgID:          req.OrgID,
		ConversationID: req.ConversationID,
		CustomerPhone:  req.CustomerPhone,
		CustomerName:   req.CustomerName,
		StoreSlug:      req.StoreSlug,
		StoreURL:       req.StoreURL,
		Mode:           req.Mode,
		Message:        req.Message,
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set(enums.HeaderInternalSecret, c.secret)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("agent client: request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("agent client: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var out chatResponse
	if err := json.Unmarshal(bodyBytes, &out); err != nil {
		return nil, fmt.Errorf("agent client: decode response: %w", err)
	}
	return &domain.AgentChatResponse{
		Reply:          out.Reply,
		HandoffToHuman: out.HandoffToHuman,
	}, nil
}
