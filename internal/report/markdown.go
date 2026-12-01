package report

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// WriteMarkdown wraps the text report in a fenced block for PR comments and CI job summaries.
func WriteMarkdown(w io.Writer, r Report, redact func(string) string) error {
	var body bytes.Buffer
	if err := WriteText(&body, r, redact); err != nil {
		return err
	}
	// The fence must be longer than any backtick run in external data.
	longest, run := 0, 0
	for _, c := range body.String() {
		if c == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	icon := map[string]string{"equal": "✅", "different": "❌", "error": "⚠️", "cancelled": "⏹️"}[r.Result]
	_, err := fmt.Fprintf(w, "### %s reqdiff: %s\n\n%sdiff\n%s%s\n", icon, text(r.Result), fence, body.String(), fence)
	return err
}
