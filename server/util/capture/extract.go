package capture

import (
	"regexp"
	"strings"
)

var urlRe = regexp.MustCompile(`https?://[^\s<>"'，。；、）)】》]+`)

func ExtractURLs(raw string) []string {
	matches := urlRe.FindAllString(raw, -1)
	if matches == nil {
		return nil
	}
	out := make([]string, 0, len(matches))
	seen := map[string]struct{}{}
	for _, m := range matches {
		for len(m) > 0 {
			last := m[len(m)-1]
			if last == '.' || last == ',' || last == ';' || last == ')' || last == ']' || last == '"' || last == '\'' {
				m = m[:len(m)-1]
				continue
			}
			break
		}
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		out = append(out, m)
	}
	return out
}
