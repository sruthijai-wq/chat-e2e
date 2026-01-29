package utils

import (
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"strings"
)

var adjectives = []string{
	"Swift", "Brave", "Clever", "Mighty", "Silent",
	"Noble", "Fierce", "Wise", "Bold", "Quick",
	"Sly", "Gentle", "Wild", "Calm", "Proud",
	"Daring", "Loyal", "Eager", "Keen", "Sharp",
	"Bright", "Cool", "Smart", "Witty", "Lucky",
	"Agile", "Strong", "Fast", "Sleek", "Stealthy",
}

var animals = []string{
	"Eagle", "Wolf", "Fox", "Bear", "Tiger",
	"Lion", "Hawk", "Panther", "Dragon", "Phoenix",
	"Falcon", "Jaguar", "Leopard", "Raven", "Owl",
	"Cobra", "Shark", "Dolphin", "Penguin", "Otter",
	"Lynx", "Puma", "Cheetah", "Viper", "Stallion",
	"Unicorn", "Griffin", "Sparrow", "Badger", "Raccoon",
}

// GenerateNickname creates a deterministic nickname from an email
// Same email will always produce the same nickname
func GenerateNickname(email string) string {
	// Convert email to lowercase for consistency
	email = strings.ToLower(strings.TrimSpace(email))

	// Generate MD5 hash of email
	hash := md5.Sum([]byte(email))

	// Use first 8 bytes for adjective, last 8 bytes for animal
	adjectiveIndex := binary.BigEndian.Uint64(hash[:8]) % uint64(len(adjectives))
	animalIndex := binary.BigEndian.Uint64(hash[8:]) % uint64(len(animals))

	nickname := fmt.Sprintf("%s %s", adjectives[adjectiveIndex], animals[animalIndex])

	return nickname
}

// GetInitials extracts initials from email (for avatars/display)
func GetInitials(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) == 0 {
		return "?"
	}

	prefix := parts[0]
	prefix = strings.ReplaceAll(prefix, ".", " ")
	prefix = strings.ReplaceAll(prefix, "_", " ")

	words := strings.Fields(prefix)
	if len(words) == 0 {
		return "?"
	}

	if len(words) == 1 {
		if len(words[0]) >= 2 {
			return strings.ToUpper(words[0][:2])
		}
		return strings.ToUpper(words[0])
	}

	// First letter of first two words
	initials := string(words[0][0]) + string(words[1][0])
	return strings.ToUpper(initials)
}
