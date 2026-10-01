package services

type IRESTAPIService interface {
	Post(source string, url string, headers map[string]string, body map[string]any) (map[string]any, error)
	Delete(source string, url string, headers map[string]string, body map[string]any) (map[string]any, error)
}
