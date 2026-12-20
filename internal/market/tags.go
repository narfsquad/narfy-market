package market

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/SoWieMarkus/gokit/apperr"
)

// Both limits are repeated in the validate tags of the request bodies.
const (
	maxTags      = 5
	maxTagLength = 24
)

// encodeTags normalizes tags and stores them as a JSON array. Tags are lower
// case without a leading #, so "#Gaming" and "gaming" are the same tag.
func encodeTags(tags []string) (string, error) {
	result := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.Join(strings.Fields(strings.TrimLeft(strings.TrimSpace(raw), "#")), " "))
		if tag == "" || utf8.RuneCountInString(tag) > maxTagLength {
			return "", apperr.Invalid("invalid_tags", fmt.Sprintf("tags must be 1 to %d characters long", maxTagLength))
		}
		if !seen[tag] {
			seen[tag] = true
			result = append(result, tag)
		}
	}
	if len(result) > maxTags {
		return "", apperr.Invalid("invalid_tags", fmt.Sprintf("a market can have at most %d tags", maxTags))
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("encode tags: %w", err)
	}
	return string(encoded), nil
}

// encodeTagsPatch is encodeTags for edits: nil keeps the current tags, an
// empty list removes them.
func encodeTagsPatch(tags []string) (*string, error) {
	if tags == nil {
		return nil, nil
	}
	encoded, err := encodeTags(tags)
	if err != nil {
		return nil, err
	}
	return &encoded, nil
}

// DecodeTags reads the JSON tags of a market or suggestion.
func DecodeTags(raw string) []string {
	tags := []string{}
	_ = json.Unmarshal([]byte(raw), &tags)
	return tags
}
