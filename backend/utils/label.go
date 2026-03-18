package utils

func IntToLabel(n int) string {
	label := ""
	for n >= 0 {
		label = string(rune('A'+(n%26))) + label
		n = n/26 - 1
	}
	return label
}
