package services

import (
	"general/services"
	"github.com/zach-klippenstein/goregen"
	"regexp"
)

type goregenXRegexpService struct {
}

var instanceGoregenXRegexpService = goregenXRegexpService{}

func (gXRS goregenXRegexpService) GenerateFromPattern(source string, pattern string) (string, error) {
	generatedStr, errorGenerateStr := regen.Generate(pattern)
	if errorGenerateStr != nil {
		return "", errorGenerateStr
	}
	return generatedStr, nil
}

func (gXRS goregenXRegexpService) HasMatchedFromIdAndPattern(source string, id string, pattern string) (bool, error) {
	hasMatched, errorMatche := regexp.MatchString(pattern, id)
	if errorMatche != nil {
		return false, errorMatche
	}
	return hasMatched, nil
}

func InstanceGoregenXRegexpService() services.IGoregenXRegexpService {
	return instanceGoregenXRegexpService
}
