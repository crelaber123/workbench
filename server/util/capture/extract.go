package capture

import (
	"regexp"
)

var urlRe = regexp.MustCompile(`https?://[^\s<>"']+`)

func ExtractURLs(raw string) []string {
	matches := urlRe.FindAllString(raw, -1)
	if matches == nil {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		// trim trailing punctuation often copied with links
		for len(m) > 0 {
			last := m[len(m)-1]
			if last == '.' || last == ',' || last == ';' || last == ')' || last == ']' {
				m = m[:len(m)-1]
				continue
			}
			break
		}
		out = append(out, m)
	}
	return out
}
