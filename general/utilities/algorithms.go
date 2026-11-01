package utilities

import (
	"fmt"
	"strconv"
	"strings"
	"time"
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

func GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(str string, defaultInt int) int {
	number, errorAtoi := strconv.Atoi(str)
	if errorAtoi != nil {
		return defaultInt
	}
	return number
}

func GetDefaultTimeIfNotExistTypeIntFromStr(str string) time.Time {
	number, errorPI := strconv.ParseInt(str, 10, 64)
	if errorPI != nil {
		return time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Unix(number, 0).UTC()
}

func GetDefaultFloatIfNotExistTypeFloatFromStrAndBitSizeAndDefaultFloat(str string, bitSize int, defaultFloat float64) float64 {
	number, errorPF := strconv.ParseFloat(str, bitSize)
	if errorPF != nil {
		return defaultFloat
	}
	return number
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
