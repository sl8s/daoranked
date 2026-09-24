package utilities

import (
	"strings"
)

func HasPathSeparatorsFromStr(str string) bool {
	if strings.ContainsAny(str, "/") {
		return true
	}
	if strings.ContainsAny(str, `\`) {
		return true
	}
	return false
}

func NotHasSuffixFromStrAndSuffix(str string, suffix string) bool {
	return !(strings.HasSuffix(str, suffix))
}
