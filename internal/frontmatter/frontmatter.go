package frontmatter

import (
	"fmt"
	"strconv"
	"strings"
)

type Meta struct {
	Mood   *int
	Health *int
	Tags   []string
}

// Render produces a buffer with frontmatter + body ready for the editor.
func Render(m Meta, body string) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	writeScale(&sb, "mood", m.Mood)
	writeScale(&sb, "health", m.Health)
	sb.WriteString("tags: " + strings.Join(m.Tags, ", ") + "\n")
	sb.WriteString("---\n")
	sb.WriteString(body)
	return sb.String()
}

func writeScale(sb *strings.Builder, key string, v *int) {
	if v != nil {
		fmt.Fprintf(sb, "%s: %d\n", key, *v)
	} else {
		fmt.Fprintf(sb, "%s:\n", key)
	}
}

func parseScale(v string) (int, bool) {
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 5 {
		return 0, false
	}
	return n, true
}

// Parse extracts meta + body from a buffer. Missing or malformed frontmatter
// returns zero Meta and the whole input as the body.
func Parse(s string) (Meta, string) {
	var m Meta
	if !strings.HasPrefix(s, "---\n") {
		return m, s
	}
	rest := s[4:]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return m, s
	}
	header := rest[:end]
	body := rest[end+5:]
	for _, line := range strings.Split(header, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "mood":
			if n, ok := parseScale(v); ok {
				m.Mood = &n
			}
		case "health":
			if n, ok := parseScale(v); ok {
				m.Health = &n
			}
		case "tags":
			for _, t := range strings.Split(v, ",") {
				t = strings.ToLower(strings.TrimSpace(t))
				if t != "" {
					m.Tags = append(m.Tags, t)
				}
			}
		}
	}
	return m, body
}
