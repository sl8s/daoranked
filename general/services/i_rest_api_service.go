package services

type IRESTAPIService interface {
	Post(url string, headers map[string]string, body map[string]any) (map[string]any, error)
	Delete(url string, headers map[string]string, body map[string]any) (map[string]any, error)
}
