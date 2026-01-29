package handlers

import (
	"chat-fiber/controllers"
	"chat-fiber/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type AdminHandler struct {
	controller   *controllers.ResponseController
	lobbyService *services.LobbyService
}

func NewAdminHandler(controller *controllers.ResponseController, lobbyService *services.LobbyService) *AdminHandler {
	return &AdminHandler{
		controller:   controller,
		lobbyService: lobbyService,
	}
}

type ClearResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Cleared int    `json:"cleared,omitempty"`
}

// ClearAllLobbies clears all lobbies from memory and Redis
func (ah *AdminHandler) ClearAllLobbies(c *fiber.Ctx) error {
	log.Println("🧹 Admin: Clear all lobbies requested")

	// Get current lobby count before clearing
	lobbies := ah.lobbyService.GetAllLobbies()
	lobbyCount := len(lobbies)

	// Clear all lobbies
	if err := ah.lobbyService.ClearAllLobbies(); err != nil {
		log.Printf("❌ Failed to clear lobbies: %v", err)
		return ah.controller.RespondError(c, fiber.StatusInternalServerError, "Failed to clear lobbies")
	}

	response := ClearResponse{
		Success: true,
		Message: "All lobbies cleared successfully",
		Cleared: lobbyCount,
	}

	log.Printf("✅ Admin: Cleared %d lobbies", lobbyCount)
	return ah.controller.RespondJSON(c, fiber.StatusOK, response)
}
