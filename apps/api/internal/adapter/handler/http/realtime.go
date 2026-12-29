package httphandler

import (
	"log/slog"
	"net/http"
	"strings"

	wsadapter "zerebro/internal/adapter/realtime/websocket"
	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type RealtimeHandler struct {
	hub            *wsadapter.Hub
	tickets        port.WSTicketStore
	allowedOrigins []string
	upgrader       websocket.Upgrader
}

func NewRealtimeHandler(hub *wsadapter.Hub, tickets port.WSTicketStore, allowedOrigins []string) *RealtimeHandler {
	h := &RealtimeHandler{
		hub:            hub,
		tickets:        tickets,
		allowedOrigins: allowedOrigins,
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		CheckOrigin:     h.checkOrigin,
	}
	return h
}

func (h *RealtimeHandler) checkOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	for _, allowed := range h.allowedOrigins {
		if allowed == "*" || strings.EqualFold(strings.TrimRight(allowed, "/"), strings.TrimRight(origin, "/")) {
			return true
		}
	}
	return false
}

// IssueTicket POST /orgs/:org_id/ws/ticket
func (h *RealtimeHandler) IssueTicket(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	userID := c.GetInt64(enums.ContextKeyUserID)
	ticket := h.tickets.Issue(orgID, userID)
	handleSuccess(c, http.StatusOK, gin.H{"ticket": ticket})
}

// ServeWS GET /ws?ticket=...
func (h *RealtimeHandler) ServeWS(c *gin.Context) {
	ticket := c.Query("ticket")
	orgID, _, ok := h.tickets.Consume(ticket)
	if !ok {
		handleError(c, domain.ErrInvalidWSTicket)
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Warn("websocket upgrade failed", "org_id", orgID, "error", err)
		return
	}
	h.hub.Register(orgID, conn)
}
