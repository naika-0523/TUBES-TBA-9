package main
func isSymbol(r rune) bool {
	switch r {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	}
	return false
}
func split(src string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
	}
}
for _, r := range src {
	switch {
	case r == ' ' || r == '\n' || r == '\r':
		flush()
	case isSymbol(r):
		flush()
		out = append(out, string(r))
	default:
		cur = append(cur, r)
	}
}
flush()
return out
}