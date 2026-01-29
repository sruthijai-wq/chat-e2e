package handlers

import (
	"chat-fiber/config"
	"chat-fiber/controllers"
	"chat-fiber/services"

	"github.com/gofiber/fiber/v2"
)

type StatusHandler struct {
	controller   *controllers.ResponseController
	lobbyService *services.LobbyService
}

func NewStatusHandler(controller *controllers.ResponseController, lobbyService *services.LobbyService) *StatusHandler {
	return &StatusHandler{
		controller:   controller,
		lobbyService: lobbyService,
	}
}

func (sh *StatusHandler) GetStatus(c *fiber.Ctx) error {
	availableLobby := sh.lobbyService.GetAvailableLobby()

	if availableLobby == nil {
		response := fiber.Map{
			"current_users": 0,
			"max_users":     config.MaxUsersPerLobby,
			"lobby_id":      "",
			"users":         []string{},
			"message":       "No active lobby available.",
		}
		return sh.controller.RespondJSON(c, fiber.StatusOK, response)
	}

	response := fiber.Map{
		"current_users": availableLobby.GetActiveUserCount(),
		"max_users":     config.MaxUsersPerLobby,
		"lobby_id":      availableLobby.ID,
		"users":         availableLobby.GetActiveUserList(),
	}

	return sh.controller.RespondJSON(c, fiber.StatusOK, response)
}
