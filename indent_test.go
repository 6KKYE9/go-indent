package indent

import "testing"

func TestIndent(t *testing.T) {
	if got := Indent("a\nb", "  "); got != "  a\n  b" {
		t.Errorf("Indent=%q", got)
	}
	if got := Indent("a\n\nb", ">>"); got != ">>a\n>>\n>>b" {
		t.Errorf("Indent blank=%q", got)
	}
	if got := IndentNonBlank("a\n\nb", ">>"); got != ">>a\n\n>>b" {
		t.Errorf("IndentNonBlank=%q", got)
	}
}
