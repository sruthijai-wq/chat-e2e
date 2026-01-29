package services

import (
	"chat-fiber/config"
	"chat-fiber/models"
	"chat-fiber/utils"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

type LobbyService struct {
	lobbies      map[string]*models.Lobby
	mu           sync.RWMutex
	Broadcast    chan BroadcastMessage
	Register     chan *models.Client
	Unregister   chan *models.Client
	redisService *RedisService
}

type BroadcastMessage struct {
	LobbyID string
	Message models.Message
}

func NewLobbyService(redisService *RedisService) *LobbyService {
	return &LobbyService{
		lobbies:      make(map[string]*models.Lobby),
		Broadcast:    make(chan BroadcastMessage),
		Register:     make(chan *models.Client),
		Unregister:   make(chan *models.Client),
		redisService: redisService,
	}
}

// RecoverLobbiesFromRedis recovers lobby state from Redis on server startup
func (ls *LobbyService) RecoverLobbiesFromRedis() error {
	log.Println("🔄 Recovering lobbies from Redis...")

	// Get all active lobby IDs
	lobbyIDs, err := ls.redisService.GetActiveLobbyIDs()
	if err != nil {
		log.Printf("⚠️ Failed to get active lobbies from Redis: %v", err)
		return err
	}

	if len(lobbyIDs) == 0 {
		log.Println("✅ No active lobbies to recover")
		return nil
	}

	log.Printf("📦 Found %d lobbies to recover: %v", len(lobbyIDs), lobbyIDs)

	recoveredCount := 0
	for _, lobbyID := range lobbyIDs {
		lobby, err := ls.redisService.GetLobby(lobbyID)
		if err != nil {
			log.Printf("⚠️ Failed to recover lobby %s: %v", lobbyID, err)
			continue
		}

		// Skip closed lobbies
		if lobby.IsClosed {
			log.Printf("⏩ Skipping closed lobby: %s", lobbyID)
			ls.redisService.DeleteLobby(lobbyID)
			continue
		}

		// Load message history from Redis
		messages, err := ls.redisService.GetMessages(lobbyID)
		if err != nil {
			log.Printf("⚠️ Failed to load messages for lobby %s: %v", lobbyID, err)
		} else {
			// Convert RedisMessages to Messages
			for _, redisMsg := range messages {
				msg := models.Message{
					Type:         redisMsg.Type,
					SystemAction: redisMsg.SystemAction,
					Username:     redisMsg.Username,
					Nickname:     redisMsg.Nickname,
					Content:      redisMsg.Content,
					LobbyID:      redisMsg.LobbyID,
					Timestamp:    redisMsg.Timestamp,
				}
				// Default to chat if type is missing (legacy support)
				if msg.Type == "" {
					msg.Type = models.MessageTypeChat
				}
				lobby.MessageHistory = append(lobby.MessageHistory, msg)
			}
			log.Printf("📚 Recovered %d messages for lobby %s", len(messages), lobbyID)
		}

		// Store in memory
		ls.mu.Lock()
		ls.lobbies[lobbyID] = lobby
		ls.mu.Unlock()

		log.Printf("✅ Recovered lobby: %s (Users: %d, Messages: %d, Active: %v, Voting: %v)",
			lobbyID, len(lobby.Users), len(lobby.MessageHistory), lobby.IsActive, lobby.VotingStarted)
		recoveredCount++
	}

	log.Printf("🎉 Lobby recovery complete: %d/%d lobbies recovered", recoveredCount, len(lobbyIDs))
	return nil
}

func (ls *LobbyService) GetOrCreateLobby() *models.Lobby {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	for _, lobby := range ls.lobbies {
		if lobby.CanAcceptNewUsers() {
			log.Printf("📍 Using existing lobby: %s (Users: %d/%d)", lobby.ID, lobby.GetUserCount(), lobby.MaxUsers)
			return lobby
		}
	}

	for _, lobby := range ls.lobbies {
		if lobby.IsFull() {
			log.Printf("❌ Active session exists. Cannot create new lobby.")
			return nil
		}
	}

	lobbyID := fmt.Sprintf("lobby-%d", time.Now().Unix())
	lobby := models.NewLobby(lobbyID, config.MaxUsersPerLobby)

	// WRITE-THROUGH: Save to memory first
	ls.lobbies[lobbyID] = lobby

	// WRITE-THROUGH: Then save to Redis
	if err := ls.redisService.CreateLobby(lobby); err != nil {
		log.Printf("⚠️ Failed to save lobby to Redis: %v (continuing with in-memory)", err)
	}

	log.Printf("🆕 Created new lobby: %s", lobbyID)
	return lobby
}

func (ls *LobbyService) GetLobby(lobbyID string) *models.Lobby {
	ls.mu.RLock()
	defer ls.mu.RUnlock()
	return ls.lobbies[lobbyID]
}

func (ls *LobbyService) GetAllLobbies() map[string]*models.Lobby {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	// Return a copy to avoid concurrent access issues
	lobbiesCopy := make(map[string]*models.Lobby)
	for k, v := range ls.lobbies {
		lobbiesCopy[k] = v
	}
	return lobbiesCopy
}

func (ls *LobbyService) GetAvailableLobby() *models.Lobby {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	for _, lobby := range ls.lobbies {
		if lobby.CanAcceptNewUsers() {
			return lobby
		}
	}

	return nil
}

func (ls *LobbyService) FindLobbyByUserEmail(email string) *models.Lobby {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	for _, lobby := range ls.lobbies {
		if lobby.IsUserInLobby(email) {
			// Check if lobby has expired
			if lobby.IsExpired(config.LobbyTTL) {
				log.Printf("⏰ Lobby %s has expired (%v since last activity), skipping",
					lobby.ID, lobby.GetTimeSinceLastActivity())
				// Will be cleaned up by background cleanup
				continue
			}

			log.Printf("🔍 Found existing lobby for %s: %s", email, lobby.ID)
			return lobby
		}
	}

	log.Printf("🔍 No existing lobby found for: %s", email)
	return nil
}

func (ls *LobbyService) Run() {
	for {
		select {
		case client := <-ls.Register:
			ls.handleRegister(client)

		case client := <-ls.Unregister:
			ls.handleUnregister(client)

		case broadcastMsg := <-ls.Broadcast:
			ls.handleBroadcast(broadcastMsg)
		}
	}
}

func (ls *LobbyService) handleRegister(client *models.Client) {
	log.Printf("🔧 handleRegister called for: %s in lobby: %s", client.Email, client.LobbyID)

	lobby := ls.GetLobby(client.LobbyID)
	if lobby == nil {
		log.Printf("❌ Lobby not found: %s", client.LobbyID)
		client.Conn.Close()
		return
	}

	// Get nickname for this user
	var nickname string
	lobby.Mu.RLock()
	if user, exists := lobby.Users[client.Email]; exists {
		nickname = user.Nickname
	}
	lobby.Mu.RUnlock()

	lobby.AddClient(client.Email, client)
	connectedCount := lobby.GetConnectedClientCount()

	// WRITE-THROUGH: Mark user as active in Redis
	if err := ls.redisService.SetUserActive(client.LobbyID, client.Email, true); err != nil {
		log.Printf("⚠️ Failed to mark user active in Redis: %v", err)
	}

	log.Printf("✅ Client registered: %s (%s) (%d/%d)", client.Email, nickname, connectedCount, config.MaxUsersPerLobby)

	// Build nickname map for all users
	nicknameMap := ls.buildNicknameMap(lobby)

	// Get discussion topic for this lobby
	topic := utils.GetTopicForLobby(client.LobbyID)

	welcomeAction := models.SystemActionWelcome
	welcomeMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &welcomeAction,
		Content:      fmt.Sprintf("Welcome back, %s! 🎉", nickname),
		LobbyID:      client.LobbyID,
		UserCount:    lobby.GetActiveUserCount(),
		MaxUsers:     config.MaxUsersPerLobby,
		UserList:     lobby.GetActiveUserList(),
		NicknameList: nicknameMap,
		Topic:        topic,
		Timestamp:    time.Now(),
	}

	log.Printf("📝 Sending welcome to: %s (UserCount: %d)", client.Email, lobby.GetActiveUserCount())
	client.Send <- welcomeMsg

	// BEFORE sending history
	messageHistory := lobby.GetMessageHistory()
	log.Printf("📚 [DEBUG] handleRegister: Lobby %s has %d history messages", client.LobbyID, len(messageHistory))
	
	for i, historyMsg := range messageHistory {
		log.Printf("   - History Msg %d: Type=%s, Action=%v", i, historyMsg.Type, historyMsg.SystemAction)
		client.Send <- historyMsg
	}

	if connectedCount == config.MaxUsersPerLobby {
		lobby.StartWebSocket()

		// WRITE-THROUGH: Update lobby state in Redis
		if err := ls.redisService.UpdateLobbyField(client.LobbyID, "websocket_started", true); err != nil {
			log.Printf("⚠️ Failed to update websocket_started in Redis: %v", err)
		}
		if err := ls.redisService.UpdateLobbyField(client.LobbyID, "is_active", true); err != nil {
			log.Printf("⚠️ Failed to update is_active in Redis: %v", err)
		}

		log.Printf("🚀 WebSocket started for lobby: %s", client.LobbyID)

		// Start voting timer (1 minute)
		go ls.startVotingTimer(client.LobbyID)
	}

	userJoinedAction := models.SystemActionUserJoined
	joinMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &userJoinedAction,
		Username:     client.Email,
		Nickname:     nickname,
		Content:      fmt.Sprintf("%s joined the chat", nickname),
		LobbyID:      client.LobbyID,
		UserCount:    lobby.GetActiveUserCount(),
		MaxUsers:     config.MaxUsersPerLobby,
		UserList:     lobby.GetActiveUserList(),
		NicknameList: nicknameMap,
		Timestamp:    time.Now(),
	}

	log.Printf("📢 [DEBUG] Queueing User Joined message for %s", client.Email)

	go func() {
		ls.Broadcast <- BroadcastMessage{
			LobbyID: client.LobbyID,
			Message: joinMsg,
		}
	}()
}

func (ls *LobbyService) handleUnregister(client *models.Client) {
	lobby := ls.GetLobby(client.LobbyID)
	if lobby == nil {
		return
	}

	// Get nickname before removing
	var nickname string
	lobby.Mu.RLock()
	if user, exists := lobby.Users[client.Email]; exists {
		nickname = user.Nickname
	}
	lobby.Mu.RUnlock()

	lobby.RemoveClient(client.Email)
	close(client.Send)
	lobby.MarkUserInactive(client.Email)

	// WRITE-THROUGH: Mark user as inactive in Redis
	if err := ls.redisService.SetUserActive(client.LobbyID, client.Email, false); err != nil {
		log.Printf("⚠️ Failed to mark user inactive in Redis: %v", err)
	}

	connectedCount := lobby.GetConnectedClientCount()

	log.Printf("👋 Client disconnected: %s (%s) (%d/%d remaining)", client.Email, nickname, connectedCount, config.MaxUsersPerLobby)

	if connectedCount == 0 && lobby.GetActiveUserCount() == 0 {
		ls.mu.Lock()
		delete(ls.lobbies, client.LobbyID)
		ls.mu.Unlock()

		// WRITE-THROUGH: Delete lobby from Redis
		if err := ls.redisService.DeleteLobby(client.LobbyID); err != nil {
			log.Printf("⚠️ Failed to delete lobby from Redis: %v", err)
		}

		log.Printf("🧹 Cleaned up empty lobby: %s", client.LobbyID)
		return
	}

	// Build nickname map
	nicknameMap := ls.buildNicknameMap(lobby)

	userLeftAction := models.SystemActionUserLeft
	leaveMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &userLeftAction,
		Username:     client.Email,
		Nickname:     nickname,
		Content:      fmt.Sprintf("%s left the chat", nickname),
		LobbyID:      client.LobbyID,
		UserCount:    lobby.GetActiveUserCount(),
		MaxUsers:     config.MaxUsersPerLobby,
		UserList:     lobby.GetActiveUserList(),
		NicknameList: nicknameMap,
		Timestamp:    time.Now(),
	}

	go func() {
		ls.Broadcast <- BroadcastMessage{
			LobbyID: client.LobbyID,
			Message: leaveMsg,
		}
	}()
}

func (ls *LobbyService) handleBroadcast(broadcastMsg BroadcastMessage) {
	log.Printf("📣 Broadcasting to lobby: %s, type: %s", broadcastMsg.LobbyID, broadcastMsg.Message.Type)

	lobby := ls.GetLobby(broadcastMsg.LobbyID)
	if lobby == nil {
		return
	}

	// Persist Chat messages AND System Actions (specifically joins/leaves)
	shouldPersist := broadcastMsg.Message.Type == models.MessageTypeChat
	if broadcastMsg.Message.Type == models.MessageTypeSystemAction && broadcastMsg.Message.SystemAction != nil {
		action := *broadcastMsg.Message.SystemAction
		if action == models.SystemActionUserJoined || action == models.SystemActionUserLeft {
			shouldPersist = true
		}
	}

	if shouldPersist {
		log.Printf("💾 [DEBUG] Persisting message: Type=%s, Action=%v, Content='%s'", 
			broadcastMsg.Message.Type, broadcastMsg.Message.SystemAction, broadcastMsg.Message.Content)
			
		lobby.AddMessageToHistory(broadcastMsg.Message)

		err := ls.redisService.PushMessage(broadcastMsg.Message)
		if err != nil {
			log.Printf("⚠️ Failed to push to Redis: %v", err)
		}
	} else {
		log.Printf("⏭️ [DEBUG] NOT Persisting message: Type=%s, Action=%v", 
			broadcastMsg.Message.Type, broadcastMsg.Message.SystemAction)
	}

	clients := lobby.GetAllClients()
	log.Printf("📤 Broadcasting to %d clients", len(clients))

	for email, client := range clients {
		select {
		case client.Send <- broadcastMsg.Message:
			log.Printf("✅ Delivered to: %s", email)
		default:
			log.Printf("❌ Failed to deliver to: %s", email)
			lobby.RemoveClient(email)
			close(client.Send)
		}
	}
}

func (ls *LobbyService) NotifyLobbyStatusChange(lobbyID string) {
	lobby := ls.GetLobby(lobbyID)
	if lobby == nil {
		return
	}

	// Build nickname map
	nicknameMap := ls.buildNicknameMap(lobby)

	statusAction := models.SystemActionStatusUpdate
	statusMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &statusAction,
		Content:      "Lobby status updated",
		LobbyID:      lobbyID,
		UserCount:    lobby.GetActiveUserCount(),
		MaxUsers:     config.MaxUsersPerLobby,
		UserList:     lobby.GetActiveUserList(),
		NicknameList: nicknameMap,
		Timestamp:    time.Now(),
	}

	go func() {
		ls.Broadcast <- BroadcastMessage{
			LobbyID: lobbyID,
			Message: statusMsg,
		}
	}()
}

// Voting methods

func (ls *LobbyService) startVotingTimer(lobbyID string) {
	log.Printf("⏰ Starting 2-minute timer for voting in lobby: %s", lobbyID)
	time.Sleep(2 * time.Minute)

	lobby := ls.GetLobby(lobbyID)
	if lobby == nil {
		return
	}

	lobby.StartVoting()

	// WRITE-THROUGH: Mark voting as started in Redis
	if err := ls.redisService.StartVoting(lobbyID); err != nil {
		log.Printf("⚠️ Failed to start voting in Redis: %v", err)
	}

	log.Printf("🗳️ Voting started for lobby: %s", lobbyID)

	// Send voting start message to all clients
	votingStartAction := models.SystemActionVotingStart
	votingStartMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &votingStartAction,
		Content:      "Voting has started! Cast your vote.",
		LobbyID:      lobbyID,
		UserList:     lobby.GetActiveUserList(),
		Timestamp:    time.Now(),
	}

	ls.Broadcast <- BroadcastMessage{
		LobbyID: lobbyID,
		Message: votingStartMsg,
	}

	// Start 1-minute voting window (or until all votes are in)
	go ls.endVotingTimer(lobbyID)
}

func (ls *LobbyService) endVotingTimer(lobbyID string) {
	log.Printf("⏰ Starting 1-minute voting window for lobby: %s", lobbyID)

	// Check every second if all users have voted
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	timeout := time.After(1 * time.Minute)

	for {
		select {
		case <-timeout:
			// 1 minute is up, end voting regardless
			log.Printf("⏱️ Voting time expired for lobby: %s", lobbyID)
			ls.announceWinner(lobbyID)
			return

		case <-ticker.C:
			// Check if all users have voted
			lobby := ls.GetLobby(lobbyID)
			if lobby == nil {
				return
			}

			voteCount := lobby.GetVoteCount()
			totalUsers := lobby.GetActiveUserCount()

			log.Printf("📊 Lobby %s: %d/%d votes", lobbyID, voteCount, totalUsers)

			if voteCount >= totalUsers {
				// All users have voted!
				log.Printf("✅ All users have voted in lobby: %s", lobbyID)
				ls.announceWinner(lobbyID)
				return
			}
		}
	}
}

func (ls *LobbyService) announceWinner(lobbyID string) {
	lobby := ls.GetLobby(lobbyID)
	if lobby == nil {
		return
	}

	winners, minVotes := lobby.CalculateWinner()

	var winnerMessage string
	if len(winners) == 1 {
		winnerMessage = fmt.Sprintf("🎉 %s is the winner with %d vote%s!",
			winners[0], minVotes, pluralize(minVotes))
	} else {
		// Multiple winners (tie)
		winnersStr := joinWithAnd(winners)
		winnerMessage = fmt.Sprintf("🎉 It's a tie! %s are the winners with %d vote%s each!",
			winnersStr, minVotes, pluralize(minVotes))
	}

	log.Printf("🏆 Voting ended for lobby: %s, Winners: %v with %d votes", lobbyID, winners, minVotes)

	// Send voting result to all clients
	votingResultAction := models.SystemActionVotingResult
	votingResultMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &votingResultAction,
		Content:      winnerMessage,
		LobbyID:      lobbyID,
		Winner:       winners[0], // For compatibility, send first winner
		WinnerVotes:  minVotes,
		UserList:     winners, // Send all winners in UserList field
		Timestamp:    time.Now(),
	}

	ls.Broadcast <- BroadcastMessage{
		LobbyID: lobbyID,
		Message: votingResultMsg,
	}

	// Wait 5 seconds, then close all connections and mark lobby as closed
	go ls.closeLobbyAfterDelay(lobbyID, 5*time.Second)
}

func (ls *LobbyService) closeLobbyAfterDelay(lobbyID string, delay time.Duration) {
	time.Sleep(delay)

	lobby := ls.GetLobby(lobbyID)
	if lobby == nil {
		return
	}

	log.Printf("🔒 Closing lobby: %s", lobbyID)

	// Mark lobby as closed
	lobby.MarkAsClosed()

	// WRITE-THROUGH: Close lobby in Redis
	if err := ls.redisService.CloseLobby(lobbyID); err != nil {
		log.Printf("⚠️ Failed to close lobby in Redis: %v", err)
	}

	// Close all client connections
	clients := lobby.GetAllClients()
	for email, client := range clients {
		log.Printf("👋 Closing connection for: %s", email)
		client.Conn.Close()
	}

	// Clean up lobby
	ls.mu.Lock()
	delete(ls.lobbies, lobbyID)
	ls.mu.Unlock()

	// WRITE-THROUGH: Delete lobby from Redis
	if err := ls.redisService.DeleteLobby(lobbyID); err != nil {
		log.Printf("⚠️ Failed to delete lobby from Redis: %v", err)
	}

	log.Printf("🧹 Lobby %s has been closed and removed", lobbyID)
}

// Helper functions

// buildNicknameMap creates a map of email to nickname for all active users in a lobby
func (ls *LobbyService) buildNicknameMap(lobby *models.Lobby) map[string]string {
	nicknameMap := make(map[string]string)
	lobby.Mu.RLock()
	for email, user := range lobby.Users {
		if user.IsActive {
			nicknameMap[email] = user.Nickname
		}
	}
	lobby.Mu.RUnlock()
	return nicknameMap
}

func pluralize(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

func joinWithAnd(items []string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	if len(items) == 2 {
		return items[0] + " and " + items[1]
	}

	// More than 2 items: "A, B, and C"
	return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
}

// CleanupExpiredLobbies removes expired lobbies periodically
func (ls *LobbyService) CleanupExpiredLobbies() {
	ticker := time.NewTicker(5 * time.Minute) // Check every 5 minutes
	defer ticker.Stop()

	for range ticker.C {
		ls.mu.Lock()
		expiredLobbies := make([]string, 0)

		for lobbyID, lobby := range ls.lobbies {
			if lobby.IsExpired(config.LobbyTTL) {
				log.Printf("🗑️ Lobby %s expired (%v since last activity), cleaning up",
					lobbyID, lobby.GetTimeSinceLastActivity())
				expiredLobbies = append(expiredLobbies, lobbyID)

				// Close all client connections
				clients := lobby.GetAllClients()
				for email, client := range clients {
					log.Printf("👋 Closing connection for: %s (expired lobby)", email)
					client.Conn.Close()
				}

				// Delete from Redis
				if err := ls.redisService.DeleteLobby(lobbyID); err != nil {
					log.Printf("⚠️ Failed to delete expired lobby from Redis: %v", err)
				}
			}
		}

		// Delete expired lobbies from memory
		for _, lobbyID := range expiredLobbies {
			delete(ls.lobbies, lobbyID)
		}

		if len(expiredLobbies) > 0 {
			log.Printf("🧹 Cleaned up %d expired lobbies", len(expiredLobbies))
		}

		ls.mu.Unlock()
	}
}

// ClearAllLobbies removes all lobbies from memory and Redis
func (ls *LobbyService) ClearAllLobbies() error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	lobbyCount := len(ls.lobbies)
	log.Printf("🧹 Clearing all lobbies (%d total)...", lobbyCount)

	// Close all client connections and delete from Redis
	for lobbyID, lobby := range ls.lobbies {
		// Close all WebSocket connections
		clients := lobby.GetAllClients()
		for email, client := range clients {
			log.Printf("👋 Closing connection for: %s (manual clear)", email)
			client.Conn.Close()
		}

		// Delete from Redis
		if err := ls.redisService.DeleteLobby(lobbyID); err != nil {
			log.Printf("⚠️ Failed to delete lobby %s from Redis: %v", lobbyID, err)
		}

		// Delete from memory
		delete(ls.lobbies, lobbyID)
	}

	log.Printf("✅ Cleared %d lobbies from memory and Redis", lobbyCount)
	return nil
}

// AddUserToLobby adds a user to a lobby with write-through caching to Redis
func (ls *LobbyService) AddUserToLobby(lobby *models.Lobby, email, nickname string) *models.User {
	// WRITE-THROUGH: Add to memory first
	user := lobby.AddUser(email, nickname)

	// WRITE-THROUGH: Then save to Redis
	if err := ls.redisService.AddUserToLobby(lobby.ID, email, nickname, user.JoinedAt); err != nil {
		log.Printf("⚠️ Failed to add user to Redis: %v (continuing with in-memory)", err)
	}

	return user
}

func (ls *LobbyService) HandleVote(lobbyID, voterEmail, votedForEmail string) bool {
	lobby := ls.GetLobby(lobbyID)
	if lobby == nil {
		return false
	}

	if !lobby.IsVotingStarted() {
		log.Printf("❌ Voting not started yet for lobby: %s", lobbyID)
		return false
	}

	success := lobby.CastVote(voterEmail, votedForEmail)
	if !success {
		log.Printf("❌ Vote failed: %s tried to vote for %s in lobby %s", voterEmail, votedForEmail, lobbyID)
		return false
	}

	// WRITE-THROUGH: Record vote in Redis
	if err := ls.redisService.CastVote(lobbyID, voterEmail, votedForEmail); err != nil {
		log.Printf("⚠️ Failed to record vote in Redis: %v (vote recorded in memory)", err)
	}

	log.Printf("✅ Vote cast: %s voted in lobby %s", voterEmail, lobbyID)

	// Broadcast voting status update (without revealing who voted for whom)
	votingStatusAction := models.SystemActionVotingStatus
	voteCount := lobby.GetVoteCount()
	statusMsg := models.Message{
		Type:         models.MessageTypeSystemAction,
		SystemAction: &votingStatusAction,
		Content:      fmt.Sprintf("%d/%d users have voted", voteCount, config.MaxUsersPerLobby),
		LobbyID:      lobbyID,
		VotesCount:   voteCount,
		Timestamp:    time.Now(),
	}

	go func() {
		ls.Broadcast <- BroadcastMessage{
			LobbyID: lobbyID,
			Message: statusMsg,
		}
	}()

	return true
}
