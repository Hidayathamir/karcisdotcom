// Package mention extracts @username mentions from free-text captions and
// comments.
//
// A mention is an '@' that is not part of a word, immediately followed by a
// username made of letters, digits, underscores and periods. Usernames are
// lowercased so @Alice and @alice address the same row; handles that cannot be
// a username (a bare '@', a leading period, punctuation) are dropped.
package mention

import (
	"strings"
	"unicode"
)

// maxLength matches the users.username column: anything longer cannot resolve
// to an existing user, so it is not worth a lookup.
const maxLength = 100

// Extract returns the distinct mentioned usernames in text, lowercased, in
// first-seen order.
func Extract(text string) []string {
	var usernames []string
	seen := make(map[string]struct{})

	for _, candidate := range candidates(text) {
		username, ok := Normalize(candidate)
		if !ok {
			continue
		}
		if _, exists := seen[username]; exists {
			continue
		}
		seen[username] = struct{}{}
		usernames = append(usernames, username)
	}

	return usernames
}

// candidates slices text at each '@' that starts a handle and keeps the
// username body that follows. An '@' preceded by a word character is part of a
// larger token (e.g. an email address), so it is skipped.
func candidates(text string) []string {
	var out []string
	runes := []rune(text)

	for i := 0; i < len(runes); i++ {
		if runes[i] != '@' {
			continue
		}
		if i > 0 && isHandleRune(runes[i-1]) {
			continue
		}

		start := i + 1
		end := start
		for end < len(runes) && isHandleRune(runes[end]) {
			end++
		}

		out = append(out, string(runes[start:end]))
		i = end - 1
	}

	return out
}

func isHandleRune(r rune) bool {
	return r == '_' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// Normalize lowercases a candidate and reports whether it is a valid username.
// It must not start or end with a period, which keeps sentence punctuation from
// being swallowed into the handle.
func Normalize(candidate string) (string, bool) {
	candidate = strings.TrimPrefix(candidate, "@")
	if candidate == "" {
		return "", false
	}

	username := strings.ToLower(candidate)
	// A sentence's trailing period is not part of the handle.
	username = strings.TrimRight(username, ".")
	if username == "" {
		return "", false
	}

	runes := []rune(username)
	if len(runes) > maxLength {
		return "", false
	}

	first := runes[0]
	if first == '.' {
		return "", false
	}
	if first != '_' && !unicode.IsLetter(first) && !unicode.IsDigit(first) {
		return "", false
	}

	return username, true
}
