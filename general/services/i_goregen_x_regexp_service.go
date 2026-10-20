package services

type IGoregenXRegexpService interface {
	GenerateFromPattern(source string, pattern string) (string, error)
	HasMatchedFromIdAndPattern(source string, id string, pattern string) (bool, error)
}
