package models

import (
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
)

type Client struct {
	Email    string
	LobbyID  string
	Conn     *websocket.Conn
	Send     chan Message
	JoinedAt time.Time
}

type Lobby struct {
	ID               string
	Users            map[string]*User
	Clients          map[string]*Client
	MaxUsers         int
	IsActive         bool
	CreatedAt        time.Time
	LastActivityAt   time.Time // Track last activity for expiration
	WebSocketStarted bool
	MessageHistory   []Message

	// Voting fields
	VotingStarted   bool
	VotingStartTime time.Time
	Votes           map[string]string // voter email -> voted for email
	HasVoted        map[string]bool   // email -> has voted

	// Closed state
	IsClosed bool

	Mu sync.RWMutex
}

func NewLobby(id string, maxUsers int) *Lobby {
	now := time.Now()
	return &Lobby{
		ID:               id,
		Users:            make(map[string]*User),
		Clients:          make(map[string]*Client),
		MaxUsers:         maxUsers,
		IsActive:         false,
		CreatedAt:        now,
		LastActivityAt:   now,
		WebSocketStarted: false,
		MessageHistory:   make([]Message, 0),
		VotingStarted:    false,
		Votes:            make(map[string]string),
		HasVoted:         make(map[string]bool),
		IsClosed:         false,
	}
}

func (l *Lobby) MarkAsClosed() {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.IsClosed = true
}

func (l *Lobby) IsLobbyClosed() bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return l.IsClosed
}

func (l *Lobby) AddUser(email string, nickname string) *User {
	l.Mu.Lock()
	defer l.Mu.Unlock()

	now := time.Now()
	l.LastActivityAt = now // Update activity

	if user, exists := l.Users[email]; exists {
		user.IsActive = true
		user.LastSeen = now
		return user
	}

	user := &User{
		Email:    email,
		Nickname: nickname,
		LobbyID:  l.ID,
		JoinedAt: now,
		IsActive: true,
		LastSeen: now,
	}
	l.Users[email] = user
	return user
}

func (l *Lobby) AddClient(email string, client *Client) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.Clients[email] = client
}

func (l *Lobby) RemoveClient(email string) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	delete(l.Clients, email)
}

func (l *Lobby) MarkUserInactive(email string) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	if user, exists := l.Users[email]; exists {
		user.IsActive = false
		user.LastSeen = time.Now()
	}
}

func (l *Lobby) GetActiveUserCount() int {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	count := 0
	for _, user := range l.Users {
		if user.IsActive {
			count++
		}
	}
	return count
}

func (l *Lobby) GetConnectedClientCount() int {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return len(l.Clients)
}

func (l *Lobby) GetActiveUserList() []string {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	userList := make([]string, 0)
	for email, user := range l.Users {
		if user.IsActive {
			userList = append(userList, email)
		}
	}
	return userList
}

func (l *Lobby) GetAllClients() map[string]*Client {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	clients := make(map[string]*Client)
	for k, v := range l.Clients {
		clients[k] = v
	}
	return clients
}

func (l *Lobby) GetMessageHistory() []Message {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	history := make([]Message, len(l.MessageHistory))
	copy(history, l.MessageHistory)
	return history
}

func (l *Lobby) AddMessageToHistory(msg Message) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.LastActivityAt = time.Now() // Update activity
	l.MessageHistory = append(l.MessageHistory, msg)
}

func (l *Lobby) StartWebSocket() {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.WebSocketStarted = true
	l.IsActive = true
}

func (l *Lobby) IsWebSocketStarted() bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return l.WebSocketStarted
}

func (l *Lobby) CanAcceptNewUsers() bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return len(l.Users) < l.MaxUsers
}

func (l *Lobby) IsUserInLobby(email string) bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	_, exists := l.Users[email]
	return exists
}

func (l *Lobby) IsFull() bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return len(l.Users) >= l.MaxUsers
}

func (l *Lobby) GetUserCount() int {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return len(l.Users)
}

// Voting methods

func (l *Lobby) StartVoting() {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.VotingStarted = true
	l.VotingStartTime = time.Now()
}

func (l *Lobby) IsVotingStarted() bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return l.VotingStarted
}

func (l *Lobby) CastVote(voterEmail, votedForEmail string) bool {
	l.Mu.Lock()
	defer l.Mu.Unlock()

	// Check if already voted
	if l.HasVoted[voterEmail] {
		return false
	}

	// Check if voting for valid user
	if _, exists := l.Users[votedForEmail]; !exists {
		return false
	}

	// Can't vote for yourself
	if voterEmail == votedForEmail {
		return false
	}

	l.LastActivityAt = time.Now() // Update activity
	l.Votes[voterEmail] = votedForEmail
	l.HasVoted[voterEmail] = true
	return true
}

func (l *Lobby) GetVoteCount() int {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return len(l.Votes)
}

func (l *Lobby) HasUserVoted(email string) bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return l.HasVoted[email]
}

func (l *Lobby) CalculateWinner() ([]string, int) {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	// Count votes for each user
	voteCount := make(map[string]int)

	// Initialize all active users with 0 votes
	for email, user := range l.Users {
		if user.IsActive {
			voteCount[email] = 0
		}
	}

	// Count the votes
	for _, votedFor := range l.Votes {
		voteCount[votedFor]++
	}

	// Find user(s) with least votes (winners)
	var winners []string
	minVotes := len(l.Users) + 1 // Start with impossible high number

	for email, count := range voteCount {
		if count < minVotes {
			minVotes = count
			winners = []string{email}
		} else if count == minVotes {
			winners = append(winners, email)
		}
	}

	return winners, minVotes
}
func (l *Lobby) GetOtherActiveUsers(excludeEmail string) []string {
	l.Mu.RLock()
	defer l.Mu.RUnlock()

	others := make([]string, 0)
	for email, user := range l.Users {
		if user.IsActive && email != excludeEmail {
			others = append(others, email)
		}
	}
	return others
}

// UpdateActivity updates the last activity timestamp
func (l *Lobby) UpdateActivity() {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.LastActivityAt = time.Now()
}

// IsExpired checks if lobby has expired based on TTL
func (l *Lobby) IsExpired(ttl time.Duration) bool {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return time.Since(l.LastActivityAt) > ttl
}

// GetTimeSinceLastActivity returns duration since last activity
func (l *Lobby) GetTimeSinceLastActivity() time.Duration {
	l.Mu.RLock()
	defer l.Mu.RUnlock()
	return time.Since(l.LastActivityAt)
}
