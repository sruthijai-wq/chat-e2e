package handlers

import (
	"chat-fiber/models"
	"chat-fiber/services"
	"log"
	"time"

	"github.com/gofiber/websocket/v2"
)

type WSHandler struct {
	lobbyService *services.LobbyService
}

func NewWSHandler(lobbyService *services.LobbyService) *WSHandler {
	return &WSHandler{
		lobbyService: lobbyService,
	}
}

func (wh *WSHandler) HandleWebSocket(c *websocket.Conn) {
	email := c.Query("email")
	lobbyID := c.Query("lobby_id")

	if email == "" || lobbyID == "" {
		log.Println("❌ WebSocket rejected: missing params")
		c.Close()
		return
	}

	lobby := wh.lobbyService.GetLobby(lobbyID)
	if lobby == nil {
		log.Printf("❌ Lobby not found: %s", lobbyID)
		c.Close()
		return
	}

	// Check if lobby is closed
	if lobby.IsLobbyClosed() {
		log.Printf("🔒 WebSocket rejected: Lobby is closed: %s", lobbyID)
		c.Close()
		return
	}

	if !lobby.IsUserInLobby(email) {
		log.Printf("❌ User not in lobby: %s", email)
		c.Close()
		return
	}

	log.Printf("🔌 WebSocket connected: %s in %s", email, lobbyID)

	client := &models.Client{
		Email:    email,
		LobbyID:  lobbyID,
		Conn:     c,
		Send:     make(chan models.Message, 256),
		JoinedAt: time.Now(),
	}

	go wh.WritePump(client)

	time.Sleep(50 * time.Millisecond)

	wh.lobbyService.Register <- client

	wh.ReadPump(client)

	log.Printf("🔌 WebSocket handler complete for: %s", email)
}

func (wh *WSHandler) ReadPump(client *models.Client) {
	defer func() {
		log.Printf("📖 ReadPump ending for: %s", client.Email)
		wh.lobbyService.Unregister <- client
		client.Conn.Close()
	}()

	for {
		var msg models.Message
		err := client.Conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("❌ Unexpected close for %s: %v", client.Email, err)
			} else {
				log.Printf("👋 Normal close for %s", client.Email)
			}
			break
		}

		// Handle different message types
		if msg.Type == models.MessageTypeVote {
			// Handle vote
			log.Printf("🗳️ Vote received from %s for %s", client.Email, msg.VotedFor)
			success := wh.lobbyService.HandleVote(client.LobbyID, client.Email, msg.VotedFor)

			if !success {
				// Send error back to this client only
				errorAction := models.SystemActionError
				errorMsg := models.Message{
					Type:         models.MessageTypeSystemAction,
					SystemAction: &errorAction,
					Content:      "Vote failed. You may have already voted or voting hasn't started.",
					LobbyID:      client.LobbyID,
					Timestamp:    time.Now(),
				}
				client.Send <- errorMsg
			}
		} else if msg.Type == models.MessageTypeChat {
			// Handle chat message
			log.Printf("📨 Received chat from %s: %s", client.Email, msg.Content)

			// Get user's nickname from lobby
			lobby := wh.lobbyService.GetLobby(client.LobbyID)
			var nickname string
			if lobby != nil {
				lobby.Mu.RLock()
				if user, exists := lobby.Users[client.Email]; exists {
					nickname = user.Nickname
				}
				lobby.Mu.RUnlock()
			}

			msg.Username = client.Email
			msg.Nickname = nickname
			msg.LobbyID = client.LobbyID
			msg.Timestamp = time.Now()

			wh.lobbyService.Broadcast <- services.BroadcastMessage{
				LobbyID: client.LobbyID,
				Message: msg,
			}
		}
	}
}

func (wh *WSHandler) WritePump(client *models.Client) {
	defer func() {
		log.Printf("✍️ WritePump ending for: %s", client.Email)
	}()

	for message := range client.Send {
		log.Printf("📤 Writing to %s: type=%s", client.Email, message.Type)
		err := client.Conn.WriteJSON(message)
		if err != nil {
			log.Printf("❌ Write error for %s: %v", client.Email, err)
			return
		}
		log.Printf("✅ Message written to: %s", client.Email)
	}
}
