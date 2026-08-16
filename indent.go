package indent

import "strings"

// Indent 给每一行加上 prefix。空行也加（这样粘回代码时对齐才好看）。
func Indent(s, prefix string) string {
	if prefix == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		lines[i] = prefix + ln
	}
	return strings.Join(lines, "\n")
}

// IndentNonBlank 只给非空行加前缀，空行保持空白。
func IndentNonBlank(s, prefix string) string {
	if prefix == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			lines[i] = prefix + ln
		}
	}
	return strings.Join(lines, "\n")
}
