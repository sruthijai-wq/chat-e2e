package config

import (
	"os"
	"strconv"
	"time"
)

var (
	MaxUsersPerLobby = 5
	ServerPort       = ":8080"
	RedisAddr        = "localhost:6379"
	RedisDB          = 0
	LobbyTTL         = 30 * time.Minute // Lobbies expire after 30 minutes of inactivity
)

func init() {
	if port := os.Getenv("SERVER_PORT"); port != "" {
		ServerPort = ":" + port
	}
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		RedisAddr = addr
	}
	if db := os.Getenv("REDIS_DB"); db != "" {
		if val, err := strconv.Atoi(db); err == nil {
			RedisDB = val
		}
	}
}
