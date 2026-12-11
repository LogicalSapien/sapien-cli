package transcripts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// maxJSONLLineBytes skips huge single-line blobs (hook stdout, embedded transcripts).
const maxJSONLLineBytes = 512 * 1024

// applyRawTranscriptFilter optionally replaces opaque JSONL with conversation-only text.
// Default strips hooks/system noise; set SAPIEN_RAW_TRANSCRIPT_FILTER=full to keep the file verbatim.
func applyRawTranscriptFilter(providerName string, raw string) string {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_RAW_TRANSCRIPT_FILTER")))
	switch s {
	case "full", "raw", "nofilter", "false", "0", "off":
		return raw
	default:
		return FilterConversation(providerName, raw)
	}
}

// FilterConversation keeps human-facing turns for Claude Code / Codex JSONL exports.
// Unknown or legacy shapes fall back to returning raw unchanged.
func FilterConversation(providerName string, raw string) string {
	switch strings.ToLower(strings.TrimSpace(providerName)) {
	case "claude":
		return filterClaudeJSONL(raw)
	case "codex":
		return filterCodexJSONL(raw)
	default:
		return raw
	}
}

func filterClaudeJSONL(raw string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "(Claude Code conversation extract — hooks/system attachments omitted)\n\n")
	n := 0
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || len(line) > maxJSONLLineBytes {
			continue
		}
		var row struct {
			Type string `json:"type"`
			Msg  *struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(line), &row) != nil || row.Msg == nil {
			continue
		}
		switch row.Type {
		case "user", "assistant":
		default:
			continue
		}
		txt := extractTextContent(row.Msg.Content)
		txt = strings.TrimSpace(txt)
		if txt == "" {
			continue
		}
		if len(txt) > 8000 {
			txt = txt[:8000] + "…"
		}
		fmt.Fprintf(&b, "[%s] %s\n", strings.ToUpper(row.Type), txt)
		n++
	}
	if n == 0 {
		return raw
	}
	return strings.TrimSpace(b.String())
}

func extractTextContent(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	switch raw[0] {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return ""
		}
		return s
	case '[':
		var blocks []map[string]interface{}
		if json.Unmarshal(raw, &blocks) != nil {
			return ""
		}
		var parts []string
		for _, blk := range blocks {
			switch blk["type"] {
			case "text":
				if t, ok := blk["text"].(string); ok {
					parts = append(parts, t)
				}
			default:
				if t, ok := blk["text"].(string); ok && strings.TrimSpace(t) != "" {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	default:
		return ""
	}
}

func filterCodexJSONL(raw string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "(Codex conversation extract — session/system blobs omitted)\n\n")
	n := 0
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || len(line) > maxJSONLLineBytes {
			continue
		}
		var obj map[string]interface{}
		if json.Unmarshal([]byte(line), &obj) != nil {
			continue
		}
		t, _ := obj["type"].(string)
		switch t {
		case "event_msg":
			payload, ok := obj["payload"].(map[string]interface{})
			if !ok {
				continue
			}
			pt, _ := payload["type"].(string)
			switch pt {
			case "user_message":
				msg, _ := payload["message"].(string)
				msg = strings.TrimSpace(msg)
				if msg != "" {
					fmt.Fprintf(&b, "[USER] %s\n", msg)
					n++
				}
			case "error":
				msg, _ := payload["message"].(string)
				msg = strings.TrimSpace(msg)
				if msg != "" {
					fmt.Fprintf(&b, "[ERROR] %s\n", msg)
					n++
				}
			}
		}
	}
	if n == 0 {
		return raw
	}
	return strings.TrimSpace(b.String())
}
