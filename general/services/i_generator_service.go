package services

type IGeneratorService interface {
	Generate(source string, data map[string]any) (map[string]any, error)
	Check(source string, data map[string]any) (map[string]any, error)
}
