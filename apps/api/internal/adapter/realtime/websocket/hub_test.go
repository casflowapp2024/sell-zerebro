package websocket

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	"github.com/gorilla/websocket"
)

func TestTicketStore_SingleUseAndExpiry(t *testing.T) {
	store := NewTicketStore(50 * time.Millisecond)
	tk := store.Issue(42, 7)

	orgID, userID, ok := store.Consume(tk)
	if !ok || orgID != 42 || userID != 7 {
		t.Fatalf("expected valid ticket (42, 7), got (%d, %d, %v)", orgID, userID, ok)
	}
	if _, _, ok := store.Consume(tk); ok {
		t.Fatal("expected ticket to be single-use")
	}

	expired := store.Issue(1, 2)
	time.Sleep(70 * time.Millisecond)
	if _, _, ok := store.Consume(expired); ok {
		t.Fatal("expected expired ticket to fail")
	}
}

func TestHub_PublishReachesConnectedOrgClient(t *testing.T) {
	hub := NewHub()
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		hub.Register(99, conn)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	client, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer client.Close()

	// Give server goroutine a moment to register.
	time.Sleep(25 * time.Millisecond)

	hub.Publish(99, domain.RealtimeEvent{
		Type:           enums.WSEventMessageCreated,
		ChannelType:    enums.ChannelTypeWhatsApp,
		OrgID:          99,
		ConversationID: 12,
		Payload:        map[string]any{"body": "hola"},
	})

	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, raw, err := client.ReadMessage()
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if !strings.Contains(string(raw), `"type":"message.created"`) || !strings.Contains(string(raw), `"body":"hola"`) {
		t.Fatalf("unexpected ws payload: %s", string(raw))
	}
}
