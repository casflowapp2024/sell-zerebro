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
	baseURL    string
}

func NewMetaCloudClient() *MetaCloudClient {
	return &MetaCloudClient{
		httpClient: &http.Client{Timeout: 20 * time.Second},
		baseURL:    enums.MetaGraphAPIBaseURL,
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

type metaMediaObject struct {
	Link     string `json:"link"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
}

type metaSendResponse struct {
	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
}

type metaMediaInfoResponse struct {
	URL      string `json:"url"`
	MimeType string `json:"mime_type"`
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

	return c.postMessage(ctx, phoneNumberID, accessToken, payload)
}

func (c *MetaCloudClient) SendMedia(ctx context.Context, phoneNumberID, accessToken, toPhone, mediaType, mediaURL, caption, filename string) (string, error) {
	mediaObj := metaMediaObject{Link: mediaURL}
	if mediaType == enums.MsgTypeImage || mediaType == enums.MsgTypeDocument || mediaType == enums.MsgTypeVideo {
		mediaObj.Caption = caption
	}
	if mediaType == enums.MsgTypeDocument && filename != "" {
		mediaObj.Filename = filename
	}

	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                toPhone,
		"type":              mediaType,
		mediaType:           mediaObj,
	}
	return c.postMessage(ctx, phoneNumberID, accessToken, payload)
}

func (c *MetaCloudClient) DownloadMedia(ctx context.Context, accessToken, mediaID string) ([]byte, string, error) {
	infoURL := fmt.Sprintf("%s/%s", c.baseURL, mediaID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, infoURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("meta media metadata fetch failed: %w", err)
	}
	defer resp.Body.Close()

	infoBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("meta media metadata status %d: %s", resp.StatusCode, string(infoBytes))
	}

	var info metaMediaInfoResponse
	if err := json.Unmarshal(infoBytes, &info); err != nil || info.URL == "" {
		return nil, "", fmt.Errorf("invalid meta media metadata response")
	}

	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)
	if err != nil {
		return nil, "", err
	}
	dlReq.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)

	dlResp, err := c.httpClient.Do(dlReq)
	if err != nil {
		return nil, "", fmt.Errorf("meta media binary download failed: %w", err)
	}
	defer dlResp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(dlResp.Body, enums.MaxInboxDocumentBytes+1))
	if err != nil {
		return nil, "", err
	}
	if dlResp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("meta media binary download status %d", dlResp.StatusCode)
	}
	mimeType := info.MimeType
	if mimeType == "" {
		mimeType = dlResp.Header.Get("Content-Type")
	}
	return data, mimeType, nil
}

func (c *MetaCloudClient) postMessage(ctx context.Context, phoneNumberID, accessToken string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("%s/%s/messages", c.baseURL, phoneNumberID)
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
