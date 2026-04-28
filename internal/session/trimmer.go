package session

import (
	"strings"
)

// TrimForHandoff keeps up to maxExchanges tail exchanges; if estimated tokens exceed maxTokens,
// oldest exchanges in that window are folded into one "Earlier in this session..." entry.
func TrimForHandoff(s *Session, maxExchanges int, maxTokens int) []Exchange {
	if maxExchanges <= 0 {
		maxExchanges = 10
	}
	if maxTokens <= 0 {
		maxTokens = 3000
	}
	ex := s.Exchanges
	if len(ex) == 0 {
		return nil
	}
	start := len(ex) - maxExchanges
	if start < 0 {
		start = 0
	}
	window := append([]Exchange(nil), ex[start:]...)

	for estimateTokens(window) > maxTokens && len(window) > 1 {
		first := window[0]
		rest := append([]Exchange(nil), window[1:]...)
		blurb := summarizeOneLine(first)
		fold := Exchange{
			ID:        "ex_fold",
			Role:      RoleUser,
			Content:   "Earlier in this session: " + blurb,
			Provider:  first.Provider,
			Timestamp: first.Timestamp,
			Truncated: true,
		}
		if len(rest) > 0 && rest[0].Truncated && strings.HasPrefix(rest[0].Content, "Earlier in this session:") {
			rest[0].Content = fold.Content + " " + strings.TrimPrefix(rest[0].Content, "Earlier in this session: ")
			window = rest
			continue
		}
		window = append([]Exchange{fold}, rest...)
	}
	return window
}

func estimateTokens(ex []Exchange) int {
	n := 0
	for _, e := range ex {
		n += len(e.Content) / 4
	}
	return n
}

func summarizeOneLine(e Exchange) string {
	line := strings.TrimSpace(e.Content)
	if len(line) > 200 {
		line = line[:200] + "…"
	}
	return string(e.Role) + ": " + line
}
