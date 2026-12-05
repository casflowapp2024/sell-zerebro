package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"zerebro/internal/enums"
)

type MetaCloudClient struct {
	httpClient *http.Client
}

func NewMetaCloudClient() *MetaCloudClient {
	return &MetaCloudClient{
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

type metaSendTextPayload struct {
	MessagingProduct string `json:"messaging_product"`
	RecipientType    string `json:"recipient_type"`
	To               string `json:"to"`
	Type             string `json:"type"`
	Text             struct {
		PreviewURL bool   `json:"preview_url"`
		Body       string `json:"body"`
	} `json:"text"`
}

type metaSendResponse struct {
	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
}

func (c *MetaCloudClient) SendText(ctx context.Context, phoneNumberID, accessToken, toPhone, body string) (string, error) {
	payload := metaSendTextPayload{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               toPhone,
		Type:             "text",
	}
	payload.Text.PreviewURL = true
	payload.Text.Body = body

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("%s/%s/messages", enums.MetaGraphAPIBaseURL, phoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("meta whatsapp send failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("meta whatsapp api status %d: %s", resp.StatusCode, string(respBytes))
	}

	var parsed metaSendResponse
	_ = json.Unmarshal(respBytes, &parsed)
	if len(parsed.Messages) > 0 {
		return parsed.Messages[0].ID, nil
	}
	return "", nil
}
