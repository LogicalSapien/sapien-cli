package capture

import "testing"

func TestExtractLastLikelyPrompt_codex(t *testing.T) {
	t.Parallel()
	sample := `
╭──╮
│ stuff
╰──╯

⚠ Heads up you have less than 5% 

› whats the answer?

• Something

› Run /review
`
	got := ExtractLastLikelyPrompt(sample)
	if got != "Run /review" {
		t.Fatalf("got %q want Run /review", got)
	}
}

func TestExtractLastLikelyPrompt_claude(t *testing.T) {
	t.Parallel()
	sample := `some banner text

❯ what is 10+5

  You've hit limit

❯ hi`
	got := ExtractLastLikelyPrompt(sample)
	if got != "hi" {
		t.Fatalf("got %q want hi", got)
	}
}

func TestExtractLastLikelyPrompt_empty(t *testing.T) {
	t.Parallel()
	if ExtractLastLikelyPrompt("") != "" {
		t.Fatal()
	}
}
