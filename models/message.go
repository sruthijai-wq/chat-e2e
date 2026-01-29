package models

import "time"

type MessageType string

const (
	MessageTypeChat         MessageType = "message"
	MessageTypeSystemAction MessageType = "system_action"
	MessageTypeVote         MessageType = "vote" // NEW: User casts a vote
)

type SystemActionType string

const (
	SystemActionWelcome      SystemActionType = "welcome"
	SystemActionUserJoined   SystemActionType = "user_joined"
	SystemActionUserLeft     SystemActionType = "user_left"
	SystemActionError        SystemActionType = "error"
	SystemActionUserList     SystemActionType = "user_list"
	SystemActionStatusUpdate SystemActionType = "status_update"
	SystemActionVotingStart  SystemActionType = "voting_start"  // NEW: Show voting UI
	SystemActionVotingStatus SystemActionType = "voting_status" // NEW: Vote count update
	SystemActionVotingResult SystemActionType = "voting_result" // NEW: Winner announcement
)

type Message struct {
	Type         MessageType       `json:"type"`
	SystemAction *SystemActionType `json:"system_action,omitempty"`
	Username     string            `json:"username,omitempty"`
	Nickname     string            `json:"nickname,omitempty"`
	Content      string            `json:"content"`
	LobbyID      string            `json:"lobby_id"`
	UserCount    int               `json:"user_count,omitempty"`
	MaxUsers     int               `json:"max_users,omitempty"`
	UserList     []string          `json:"user_list,omitempty"`
	NicknameList map[string]string `json:"nickname_list,omitempty"`
	Topic        string            `json:"topic,omitempty"` // Discussion topic for the lobby
	Timestamp    time.Time         `json:"timestamp"`

	// Voting specific fields
	VotedFor    string `json:"voted_for,omitempty"`    // Who this user voted for
	VotesCount  int    `json:"votes_count,omitempty"`  // Number of votes cast so far
	Winner      string `json:"winner,omitempty"`       // Winner's email
	WinnerVotes int    `json:"winner_votes,omitempty"` // Number of votes winner got
}

type RedisMessage struct {
	Username     string            `json:"username"`
	Nickname     string            `json:"nickname,omitempty"`
	Content      string            `json:"content"`
	LobbyID      string            `json:"lobby_id"`
	Type         MessageType       `json:"type"`
	SystemAction *SystemActionType `json:"system_action,omitempty"`
	Timestamp    time.Time         `json:"timestamp"`
	MessageID    string            `json:"message_id"`
}
