package utils

import (
	"math/rand"
	"time"
)

var topics = []string{
	"If you could have dinner with any historical figure, who would it be?",
	"What's the most interesting place you've ever visited?",
	"If you could learn any skill instantly, what would it be?",
	"What's your favorite book or movie and why?",
	"If you could live in any era, past or future, when would it be?",
	"What's the best advice you've ever received?",
	"If you could have any superpower, what would it be?",
	"What's your dream job or career?",
	"What's the most adventurous thing you've ever done?",
	"If you could master any musical instrument, which would you choose?",
	"What's your favorite way to spend a weekend?",
	"If you could teleport anywhere right now, where would you go?",
	"What's something you're passionate about?",
	"If you could solve one world problem, what would it be?",
	"What's your favorite childhood memory?",
	"If you could have any animal as a pet, what would it be?",
	"What's the most useful thing you own?",
	"If you could switch lives with anyone for a day, who would it be?",
	"What's your favorite season and why?",
	"If you could invent something, what would it be?",
	"What's the best meal you've ever had?",
	"If you could time travel, would you go to the past or future?",
	"What's your hidden talent?",
	"If you won the lottery, what's the first thing you'd do?",
	"What's your favorite way to relax?",
	"If you could be fluent in any language, which would you choose?",
	"What's the most inspiring quote you know?",
	"If you could create a new holiday, what would it celebrate?",
	"What's your favorite thing about technology?",
	"If you could have coffee with any celebrity, who would it be?",
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GetRandomTopic returns a random discussion topic
func GetRandomTopic() string {
	return topics[rand.Intn(len(topics))]
}

// GetTopicForLobby returns a consistent topic for a lobby based on its ID
func GetTopicForLobby(lobbyID string) string {
	// Use lobby ID as seed for consistent topic per lobby
	seed := int64(0)
	for _, char := range lobbyID {
		seed += int64(char)
	}

	r := rand.New(rand.NewSource(seed))
	return topics[r.Intn(len(topics))]
}
