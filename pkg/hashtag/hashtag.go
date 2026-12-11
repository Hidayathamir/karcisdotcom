// Package hashtag extracts hashtags from free-text captions.
//
// The syntax follows a social feed's convention: a '#' immediately followed by
// a tag made of letters, digits and underscores. Tags are lowercased so #Go and
// #go address the same row, and anything that cannot be a tag (a bare '#', a
// digits-only run such as '#2024', punctuation) is dropped instead of stored.
package hashtag

import (
	"strings"
	"unicode"
)

// maxLength is the longest tag accepted, counted in runes.
const maxLength = 100

// Extract returns the distinct hashtags in caption, lowercased, in first-seen
// order. Invalid candidates are ignored rather than reported.
func Extract(caption string) []string {
	var tags []string
	seen := make(map[string]struct{})

	for _, candidate := range candidates(caption) {
		tag, ok := Normalize(candidate)
		if !ok {
			continue
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		tags = append(tags, tag)
	}

	return tags
}

// candidates slices caption at each '#' and keeps the tag body that follows.
func candidates(caption string) []string {
	var out []string
	runes := []rune(caption)

	for i := 0; i < len(runes); i++ {
		if runes[i] != '#' {
			continue
		}

		start := i + 1
		end := start
		for end < len(runes) && isTagRune(runes[end]) {
			end++
		}

		out = append(out, string(runes[start:end]))
		i = end - 1
	}

	return out
}

func isTagRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// Normalize lowercases a candidate and reports whether it is a valid tag. It
// must start with a letter or underscore so '#123' never becomes a tag. Input
// may keep its leading '#'; callers reading a tag from a path use this to turn
// 'Travel' into 'travel' before querying.
func Normalize(candidate string) (string, bool) {
	candidate = strings.TrimPrefix(candidate, "#")
	if candidate == "" {
		return "", false
	}

	tag := strings.ToLower(candidate)
	runes := []rune(tag)
	if len(runes) > maxLength {
		return "", false
	}

	first := runes[0]
	if first != '_' && !unicode.IsLetter(first) {
		return "", false
	}

	return tag, true
}
