package services

import (
	"chat-fiber/config"
	"chat-fiber/models"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisService() *RedisService {
	rdb := redis.NewClient(&redis.Options{
		Addr:     config.RedisAddr,
		Password: "",
		DB:       config.RedisDB,
	})

	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Failed to connect to Redis: %v", err)
	}

	log.Println("✅ Connected to Redis successfully")
	return &RedisService{
		client: rdb,
		ctx:    ctx,
	}
}

func (rs *RedisService) PushMessage(msg models.Message) error {
	messageID := fmt.Sprintf("msg_%s_%d_%s", msg.LobbyID, msg.Timestamp.Unix(), msg.Username)

	redisMsg := models.RedisMessage{
		Username:     msg.Username,
		Nickname:     msg.Nickname,
		Content:      msg.Content,
		LobbyID:      msg.LobbyID,
		Type:         msg.Type,
		SystemAction: msg.SystemAction,
		Timestamp:    msg.Timestamp,
		MessageID:    messageID,
	}

	msgJSON, err := json.Marshal(redisMsg)
	if err != nil {
		log.Printf("❌ Failed to marshal message to JSON: %v", err)
		return err
	}

	queueKey := fmt.Sprintf("chat:lobby:%s:messages", msg.LobbyID)
	err = rs.client.RPush(rs.ctx, queueKey, msgJSON).Err()
	if err != nil {
		log.Printf("❌ Failed to push message to Redis: %v", err)
		return err
	}

	log.Printf("✅ Message pushed to Redis queue [%s]: %s - %s", msg.LobbyID, msg.Username, msg.Content)
	return nil
}

func (rs *RedisService) GetMessages(lobbyID string) ([]models.RedisMessage, error) {
	queueKey := fmt.Sprintf("chat:lobby:%s:messages", lobbyID)
	messages, err := rs.client.LRange(rs.ctx, queueKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	var redisMessages []models.RedisMessage
	for _, msgStr := range messages {
		var msg models.RedisMessage
		if err := json.Unmarshal([]byte(msgStr), &msg); err != nil {
			log.Printf("⚠️ Failed to unmarshal message: %v", err)
			continue
		}
		redisMessages = append(redisMessages, msg)
	}

	return redisMessages, nil
}

func (rs *RedisService) Close() {
	rs.client.Close()
}

// ============================================
// Lobby Management Methods
// ============================================

// CreateLobby saves a new lobby to Redis
func (rs *RedisService) CreateLobby(lobby *models.Lobby) error {
	lobbyKey := fmt.Sprintf("lobby:%s", lobby.ID)

	// Store lobby metadata as hash
	err := rs.client.HSet(rs.ctx, lobbyKey, map[string]interface{}{
		"id":                lobby.ID,
		"max_users":         lobby.MaxUsers,
		"created_at":        lobby.CreatedAt.Format(time.RFC3339),
		"is_active":         lobby.IsActive,
		"websocket_started": lobby.WebSocketStarted,
		"is_closed":         lobby.IsClosed,
		"voting_started":    lobby.VotingStarted,
	}).Err()

	if err != nil {
		log.Printf("❌ Failed to create lobby in Redis: %v", err)
		return err
	}

	// Add to active lobbies set
	rs.client.SAdd(rs.ctx, "active_lobbies", lobby.ID)

	// Set expiration (24 hours)
	rs.client.Expire(rs.ctx, lobbyKey, 24*time.Hour)

	log.Printf("✅ Lobby created in Redis: %s", lobby.ID)
	return nil
}

// GetLobby retrieves lobby metadata from Redis
func (rs *RedisService) GetLobby(lobbyID string) (*models.Lobby, error) {
	lobbyKey := fmt.Sprintf("lobby:%s", lobbyID)

	result, err := rs.client.HGetAll(rs.ctx, lobbyKey).Result()
	if err != nil {
		return nil, err
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("lobby not found: %s", lobbyID)
	}

	// Parse lobby data
	lobby := &models.Lobby{
		ID:               result["id"],
		Users:            make(map[string]*models.User),
		Clients:          make(map[string]*models.Client),
		MessageHistory:   make([]models.Message, 0),
		Votes:            make(map[string]string),
		HasVoted:         make(map[string]bool),
		IsActive:         result["is_active"] == "true",
		WebSocketStarted: result["websocket_started"] == "true",
		IsClosed:         result["is_closed"] == "true",
		VotingStarted:    result["voting_started"] == "true",
	}

	// Parse max_users
	if maxUsers, ok := result["max_users"]; ok {
		fmt.Sscanf(maxUsers, "%d", &lobby.MaxUsers)
	}

	// Parse created_at
	if createdAt, ok := result["created_at"]; ok {
		lobby.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	}

	// Load users
	users, err := rs.GetLobbyUsers(lobbyID)
	if err == nil {
		lobby.Users = users
	}

	return lobby, nil
}

// UpdateLobbyField updates a single lobby field in Redis
func (rs *RedisService) UpdateLobbyField(lobbyID, field string, value interface{}) error {
	lobbyKey := fmt.Sprintf("lobby:%s", lobbyID)
	return rs.client.HSet(rs.ctx, lobbyKey, field, value).Err()
}

// GetActiveLobbyIDs returns all active lobby IDs
func (rs *RedisService) GetActiveLobbyIDs() ([]string, error) {
	return rs.client.SMembers(rs.ctx, "active_lobbies").Result()
}

// CloseLobby marks a lobby as closed and removes from active set
func (rs *RedisService) CloseLobby(lobbyID string) error {
	lobbyKey := fmt.Sprintf("lobby:%s", lobbyID)

	// Mark as closed
	err := rs.client.HSet(rs.ctx, lobbyKey, "is_closed", true).Err()
	if err != nil {
		return err
	}

	// Remove from active lobbies
	rs.client.SRem(rs.ctx, "active_lobbies", lobbyID)

	log.Printf("✅ Lobby closed in Redis: %s", lobbyID)
	return nil
}

// DeleteLobby completely removes a lobby from Redis
func (rs *RedisService) DeleteLobby(lobbyID string) error {
	lobbyKey := fmt.Sprintf("lobby:%s", lobbyID)
	usersKey := fmt.Sprintf("lobby:%s:users", lobbyID)
	votesKey := fmt.Sprintf("lobby:%s:votes", lobbyID)
	hasVotedKey := fmt.Sprintf("lobby:%s:has_voted", lobbyID)
	messagesKey := fmt.Sprintf("chat:lobby:%s:messages", lobbyID)

	// Delete all keys
	rs.client.Del(rs.ctx, lobbyKey, usersKey, votesKey, hasVotedKey, messagesKey)
	rs.client.SRem(rs.ctx, "active_lobbies", lobbyID)

	log.Printf("🗑️ Lobby deleted from Redis: %s", lobbyID)
	return nil
}

// ============================================
// User Management Methods
// ============================================

// AddUserToLobby adds a user to a lobby in Redis
func (rs *RedisService) AddUserToLobby(lobbyID, email, nickname string, joinedAt time.Time) error {
	usersKey := fmt.Sprintf("lobby:%s:users", lobbyID)

	userDataMap := map[string]interface{}{
		"email":     email,
		"nickname":  nickname,
		"joined_at": joinedAt.Format(time.RFC3339),
		"is_active": true,
		"last_seen": time.Now().Format(time.RFC3339),
	}

	userData, err := json.Marshal(userDataMap)
	if err != nil {
		return err
	}

	err = rs.client.HSet(rs.ctx, usersKey, email, userData).Err()
	if err != nil {
		log.Printf("❌ Failed to add user to Redis: %v", err)
		return err
	}

	log.Printf("✅ User added to Redis: %s in lobby %s", email, lobbyID)
	return nil
}

// GetLobbyUsers retrieves all users in a lobby from Redis
func (rs *RedisService) GetLobbyUsers(lobbyID string) (map[string]*models.User, error) {
	usersKey := fmt.Sprintf("lobby:%s:users", lobbyID)

	usersData, err := rs.client.HGetAll(rs.ctx, usersKey).Result()
	if err != nil {
		return nil, err
	}

	users := make(map[string]*models.User)
	for email, userData := range usersData {
		var userMap map[string]interface{}
		if err := json.Unmarshal([]byte(userData), &userMap); err != nil {
			log.Printf("⚠️ Failed to unmarshal user data: %v", err)
			continue
		}

		user := &models.User{
			Email:    email,
			Nickname: userMap["nickname"].(string),
			LobbyID:  lobbyID,
			IsActive: userMap["is_active"].(bool),
		}

		// Parse timestamps
		if joinedAt, ok := userMap["joined_at"].(string); ok {
			user.JoinedAt, _ = time.Parse(time.RFC3339, joinedAt)
		}
		if lastSeen, ok := userMap["last_seen"].(string); ok {
			user.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
		}

		users[email] = user
	}

	return users, nil
}

// SetUserActive updates a user's active status in Redis
func (rs *RedisService) SetUserActive(lobbyID, email string, active bool) error {
	usersKey := fmt.Sprintf("lobby:%s:users", lobbyID)

	// Get existing user data
	userData, err := rs.client.HGet(rs.ctx, usersKey, email).Result()
	if err != nil {
		return err
	}

	var userMap map[string]interface{}
	if err := json.Unmarshal([]byte(userData), &userMap); err != nil {
		return err
	}

	// Update active status and last seen
	userMap["is_active"] = active
	userMap["last_seen"] = time.Now().Format(time.RFC3339)

	updatedData, err := json.Marshal(userMap)
	if err != nil {
		return err
	}

	return rs.client.HSet(rs.ctx, usersKey, email, updatedData).Err()
}

// RemoveUserFromLobby removes a user from a lobby in Redis
func (rs *RedisService) RemoveUserFromLobby(lobbyID, email string) error {
	usersKey := fmt.Sprintf("lobby:%s:users", lobbyID)
	return rs.client.HDel(rs.ctx, usersKey, email).Err()
}

// GetUserCount returns the number of active users in a lobby
func (rs *RedisService) GetUserCount(lobbyID string) (int, error) {
	users, err := rs.GetLobbyUsers(lobbyID)
	if err != nil {
		return 0, err
	}

	activeCount := 0
	for _, user := range users {
		if user.IsActive {
			activeCount++
		}
	}

	return activeCount, nil
}

// ============================================
// Voting Management Methods
// ============================================

// StartVoting marks voting as started in Redis
func (rs *RedisService) StartVoting(lobbyID string) error {
	lobbyKey := fmt.Sprintf("lobby:%s", lobbyID)
	return rs.client.HSet(rs.ctx, lobbyKey, map[string]interface{}{
		"voting_started":    true,
		"voting_start_time": time.Now().Format(time.RFC3339),
	}).Err()
}

// CastVote records a vote in Redis (atomic operation)
func (rs *RedisService) CastVote(lobbyID, voterEmail, votedForEmail string) error {
	votesKey := fmt.Sprintf("lobby:%s:votes", lobbyID)
	hasVotedKey := fmt.Sprintf("lobby:%s:has_voted", lobbyID)

	// Check if user has already voted
	hasVoted, err := rs.client.SIsMember(rs.ctx, hasVotedKey, voterEmail).Result()
	if err != nil {
		return err
	}

	if hasVoted {
		return fmt.Errorf("user %s has already voted", voterEmail)
	}

	// Use pipeline for atomic operation
	pipe := rs.client.Pipeline()
	pipe.HSet(rs.ctx, votesKey, voterEmail, votedForEmail)
	pipe.SAdd(rs.ctx, hasVotedKey, voterEmail)
	_, err = pipe.Exec(rs.ctx)

	if err == nil {
		log.Printf("✅ Vote recorded in Redis: %s voted for %s in lobby %s", voterEmail, votedForEmail, lobbyID)
	}

	return err
}

// GetVotes retrieves all votes for a lobby
func (rs *RedisService) GetVotes(lobbyID string) (map[string]string, error) {
	votesKey := fmt.Sprintf("lobby:%s:votes", lobbyID)
	return rs.client.HGetAll(rs.ctx, votesKey).Result()
}

// GetVoteCount returns the number of votes cast in a lobby
func (rs *RedisService) GetVoteCount(lobbyID string) (int, error) {
	hasVotedKey := fmt.Sprintf("lobby:%s:has_voted", lobbyID)
	count, err := rs.client.SCard(rs.ctx, hasVotedKey).Result()
	return int(count), err
}

// HasUserVoted checks if a user has voted
func (rs *RedisService) HasUserVoted(lobbyID, email string) (bool, error) {
	hasVotedKey := fmt.Sprintf("lobby:%s:has_voted", lobbyID)
	return rs.client.SIsMember(rs.ctx, hasVotedKey, email).Result()
}
