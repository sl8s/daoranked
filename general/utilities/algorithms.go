package utilities

import (
	"strings"
	"time"
	"fmt"
)

func GetStringFromSizeAndStr(size int64, str string) string {
	if size <= 0 {
		return str
	}
	return fmt.Sprintf("\n%s", str)
}

func GetDefaultTime() time.Time {
	return time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)
}

func DeterminingTheTimeFromLayoutAndAt(layout string, at string) time.Time {
	objectTime, errorObjectTime := time.Parse(layout, at)
	if errorObjectTime != nil {
		return time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)
	}
	return objectTime
}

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
