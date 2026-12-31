package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"zerebro/internal/core/domain"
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

type metaPhoneCheckResponse struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	VerifiedName       string `json:"verified_name"`
	QualityRating      string `json:"quality_rating"`
	Status             string `json:"status"`
	Error              *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
}

type metaSubscribedAppsResponse struct {
	Data []struct {
		WhatsAppBusinessAPI struct {
			ID string `json:"id"`
		} `json:"whatsapp_business_api_data"`
	} `json:"data"`
}

type metaSubscribeAppResponse struct {
	Success bool `json:"success"`
	Error   *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
}

// SubscribeApp registers this app as a webhook subscriber on the given WhatsApp Business Account.
// Meta requires this per-WABA call (separate from verifying the webhook URL at the App level)
// before it will deliver any message/status events for that business's phone numbers.
func (c *MetaCloudClient) SubscribeApp(ctx context.Context, wabaID, accessToken string) error {
	url := fmt.Sprintf("%s/%s/subscribed_apps", c.baseURL, wabaID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("meta subscribe app failed: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var parsed metaSubscribeAppResponse
	_ = json.Unmarshal(raw, &parsed)

	if resp.StatusCode >= 300 || parsed.Error != nil {
		if parsed.Error != nil {
			return fmt.Errorf("%s", domain.MapMetaErrorCode(parsed.Error.Code, parsed.Error.Message))
		}
		return fmt.Errorf("meta subscribe app status %d: %s", resp.StatusCode, string(raw))
	}
	return nil
}

// CheckConnection queries Meta Graph API to verify credentials, phone status, and optional WABA webhook subscription.
func (c *MetaCloudClient) CheckConnection(ctx context.Context, phoneNumberID, wabaID, accessToken string) (*domain.WAChannelCheckResult, error) {
	url := fmt.Sprintf("%s/%s?fields=display_phone_number,verified_name,quality_rating,status", c.baseURL, phoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &domain.WAChannelCheckResult{
			Connected: false,
			Error:     "No se pudo conectar con Meta Graph API: " + err.Error(),
		}, nil
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var parsed metaPhoneCheckResponse
	_ = json.Unmarshal(raw, &parsed)

	if resp.StatusCode >= 300 || parsed.Error != nil {
		errMsg := fmt.Sprintf("Error de Meta (HTTP %d)", resp.StatusCode)
		if parsed.Error != nil {
			errMsg = domain.MapMetaErrorCode(parsed.Error.Code, parsed.Error.Message)
		}
		return &domain.WAChannelCheckResult{
			Connected: false,
			Error:     errMsg,
		}, nil
	}

	result := &domain.WAChannelCheckResult{
		Connected:     true,
		DisplayPhone:  parsed.DisplayPhoneNumber,
		VerifiedName:  parsed.VerifiedName,
		QualityRating: parsed.QualityRating,
		PhoneStatus:   parsed.Status,
	}

	if wabaID != "" {
		subURL := fmt.Sprintf("%s/%s/subscribed_apps", c.baseURL, wabaID)
		subReq, err := http.NewRequestWithContext(ctx, http.MethodGet, subURL, nil)
		if err == nil {
			subReq.Header.Set("Authorization", enums.AuthBearerPrefix+accessToken)
			if subResp, err := c.httpClient.Do(subReq); err == nil {
				defer subResp.Body.Close()
				if subResp.StatusCode < 300 {
					var subParsed metaSubscribedAppsResponse
					subRaw, _ := io.ReadAll(subResp.Body)
					if json.Unmarshal(subRaw, &subParsed) == nil {
						subscribed := len(subParsed.Data) > 0
						result.WebhookSubscribed = &subscribed
					}
				}
			}
		}
	}

	return result, nil
}
