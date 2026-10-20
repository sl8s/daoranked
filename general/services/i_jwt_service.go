package services

type IJWTService interface {
	Encode(source string, payload map[string]any) (string, error)
	Decode(source string, token string) (map[string]any, error)
}
