package handlers

import (
	"chat-fiber/config"
	"chat-fiber/controllers"
	"chat-fiber/services"
	"chat-fiber/utils"
	"log"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	controller   *controllers.ResponseController
	lobbyService *services.LobbyService
}

func NewAuthHandler(controller *controllers.ResponseController, lobbyService *services.LobbyService) *AuthHandler {
	return &AuthHandler{
		controller:   controller,
		lobbyService: lobbyService,
	}
}

type LoginRequest struct {
	Email string `json:"email"`
}

type LoginResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	LobbyID      string `json:"lobby_id,omitempty"`
	Email        string `json:"email,omitempty"`
	Nickname     string `json:"nickname,omitempty"`
	WebsocketUrl string `json:"websocket_url,omitempty"`
}

func (ah *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return ah.controller.RespondError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Email == "" {
		return ah.controller.RespondError(c, fiber.StatusBadRequest, "Email is required")
	}

	log.Printf("📧 Login request from: %s", req.Email)

	// Generate nickname from email
	nickname := utils.GenerateNickname(req.Email)
	log.Printf("🎭 Generated nickname: %s for %s", nickname, req.Email)

	// Construct WebSocket URL
	websocketUrl := ah.getWebSocketURL(c)

	existingLobby := ah.lobbyService.FindLobbyByUserEmail(req.Email)

	if existingLobby != nil {
		// Check if lobby is closed
		if existingLobby.IsLobbyClosed() {
			log.Printf("🔒 Lobby is closed, cannot rejoin: %s", req.Email)
			response := LoginResponse{
				Success: false,
				Message: "This lobby session has ended. Please refresh to join a new session.",
			}
			return ah.controller.RespondJSON(c, fiber.StatusForbidden, response)
		}

		user := ah.lobbyService.AddUserToLobby(existingLobby, req.Email, nickname)
		log.Printf("🔄 User reconnecting: %s (%s) → %s", req.Email, nickname, existingLobby.ID)

		ah.lobbyService.NotifyLobbyStatusChange(existingLobby.ID)

		response := LoginResponse{
			Success:      true,
			Message:      "Reconnecting to your lobby. You'll see all previous messages.",
			LobbyID:      existingLobby.ID,
			Email:        user.Email,
			Nickname:     user.Nickname,
			WebsocketUrl: websocketUrl,
		}
		return ah.controller.RespondJSON(c, fiber.StatusOK, response)
	}

	lobby := ah.lobbyService.GetOrCreateLobby()

	if lobby == nil {
		log.Printf("❌ No available lobby for: %s", req.Email)
		response := LoginResponse{
			Success: false,
			Message: "A chat session is currently in progress. Please wait.",
		}
		return ah.controller.RespondJSON(c, fiber.StatusServiceUnavailable, response)
	}

	log.Printf("📦 Got lobby: %s (Users: %d/%d)", lobby.ID, lobby.GetUserCount(), config.MaxUsersPerLobby)

	if !lobby.CanAcceptNewUsers() {
		log.Printf("❌ Lobby full: %s", req.Email)
		response := LoginResponse{
			Success: false,
			Message: "Lobby is full. Please wait.",
		}
		return ah.controller.RespondJSON(c, fiber.StatusServiceUnavailable, response)
	}

	user := ah.lobbyService.AddUserToLobby(lobby, req.Email, nickname)
	log.Printf("✅ New user added: %s (%s) (Now: %d/%d)", req.Email, nickname, lobby.GetUserCount(), config.MaxUsersPerLobby)

	ah.lobbyService.NotifyLobbyStatusChange(lobby.ID)

	response := LoginResponse{
		Success:      true,
		Message:      "User registered successfully",
		LobbyID:      lobby.ID,
		Email:        user.Email,
		Nickname:     user.Nickname,
		WebsocketUrl: websocketUrl,
	}

	return ah.controller.RespondJSON(c, fiber.StatusOK, response)
}

// getWebSocketURL constructs the WebSocket URL based on the request
func (ah *AuthHandler) getWebSocketURL(c *fiber.Ctx) string {
	// Determine protocol (ws or wss)
	protocol := "ws"
	if c.Protocol() == "https" {
		protocol = "wss"
	}

	// Get host from request
	host := c.Hostname()

	// If host doesn't include port and we're in development, add :8080
	if host == "localhost" || host == "127.0.0.1" {
		host = host + ":8080"
	}

	// Construct WebSocket URL
	websocketUrl := protocol + "://" + host + "/ws"

	log.Printf("🔗 WebSocket URL: %s", websocketUrl)

	return websocketUrl
}
