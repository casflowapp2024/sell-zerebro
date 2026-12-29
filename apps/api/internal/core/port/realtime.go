package port

import "zerebro/internal/core/domain"

// RealtimeBroadcaster pushes live events to connected organization dashboard clients.
type RealtimeBroadcaster interface {
	Publish(orgID int64, event domain.RealtimeEvent)
}

// WSTicketStore issues and consumes single-use short-lived WebSocket connection tickets.
type WSTicketStore interface {
	Issue(orgID, userID int64) string
	Consume(ticket string) (orgID int64, userID int64, ok bool)
}
