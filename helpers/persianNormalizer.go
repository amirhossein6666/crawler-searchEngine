package helpers

import "strings"

func NormalizePersian(input string) string {
	r := strings.NewReplacer(
		"ي", "ی",
		"ك", "ک",
		"¬", " ",
		"", " ",
	)
	return r.Replace(input)
}
