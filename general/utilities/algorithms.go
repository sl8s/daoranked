package utilities

import (
	"strings"
)

func GetNewStrIfNotHasPathSeparators(str string, newStr string) string {
	if strings.ContainsAny(str, "/") {
		return str
	}
	if strings.ContainsAny(str, `\`) {
		return str
	}
	return newStr
}
