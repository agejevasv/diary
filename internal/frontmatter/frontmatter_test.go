package frontmatter

import (
	"reflect"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		meta Meta
		body string
	}{
		{"full", Meta{Mood: ptr(4), Health: ptr(3), Tags: []string{"work", "travel"}}, "body text\n"},
		{"empty meta", Meta{}, "body"},
		{"only tags", Meta{Tags: []string{"x"}}, "body"},
		{"only mood", Meta{Mood: ptr(1)}, "body"},
		{"no body", Meta{Mood: ptr(5)}, ""},
		{"multiline body", Meta{Health: ptr(2)}, "line 1\nline 2\nline 3\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rendered := Render(c.meta, c.body)
			meta, body := Parse(rendered)
			if !reflect.DeepEqual(meta, c.meta) {
				t.Errorf("meta mismatch:\n got: %+v\nwant: %+v", meta, c.meta)
			}
			if body != c.body {
				t.Errorf("body mismatch:\n got: %q\nwant: %q", body, c.body)
			}
		})
	}
}

func TestParseNoFrontmatter(t *testing.T) {
	meta, body := Parse("just a body, no header here\n")
	if meta.Mood != nil || meta.Health != nil || len(meta.Tags) != 0 {
		t.Errorf("expected zero meta, got %+v", meta)
	}
	if body != "just a body, no header here\n" {
		t.Errorf("body should pass through, got %q", body)
	}
}

func TestParseUnterminatedFrontmatter(t *testing.T) {
	// Missing closing "---" line: whole input is treated as body.
	meta, body := Parse("---\nmood: 3\nbody continues here\n")
	if meta.Mood != nil {
		t.Errorf("mood should not parse from unterminated frontmatter, got %d", *meta.Mood)
	}
	if body != "---\nmood: 3\nbody continues here\n" {
		t.Errorf("body should be the full input, got %q", body)
	}
}

func TestParseMoodOutOfRange(t *testing.T) {
	for _, v := range []string{"0", "6", "-1", "abc", ""} {
		meta, _ := Parse("---\nmood: " + v + "\n---\nbody")
		if meta.Mood != nil {
			t.Errorf("mood %q should be rejected, got %d", v, *meta.Mood)
		}
	}
}

func TestParseTagsLowercasedAndTrimmed(t *testing.T) {
	meta, _ := Parse("---\ntags:  WORK ,   Travel ,  ,  trip  \n---\nbody")
	want := []string{"work", "travel", "trip"}
	if !reflect.DeepEqual(meta.Tags, want) {
		t.Errorf("tags: got %v want %v", meta.Tags, want)
	}
}

func TestParseUnknownKeysIgnored(t *testing.T) {
	meta, body := Parse("---\nmood: 4\nfoo: bar\ngarbage line\n---\nbody")
	if meta.Mood == nil || *meta.Mood != 4 {
		t.Errorf("mood: got %v want 4", meta.Mood)
	}
	if body != "body" {
		t.Errorf("body: got %q want %q", body, "body")
	}
}
