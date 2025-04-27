package websocketservice

import "gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/handlers/websocket/hub"

type WebSocketService struct {
	Hub *hub.Hub
}

func NewWebSocketService(h *hub.Hub) *WebSocketService {
	return &WebSocketService{Hub: h}
}

func (s *WebSocketService) Publish(group, role string, data []byte) {
	s.Hub.Broadcast <- hub.Message{
		Group: group,
		Role:  role,
		Data:  data,
	}
}
