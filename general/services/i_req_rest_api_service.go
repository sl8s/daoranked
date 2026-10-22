package services

type IReqRESTAPIService interface {
	Get(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error)
	GetImage(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error)
	Post(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]any, error)
	Delete(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]any, error)
	PostFileAppWrite(source string, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte) (map[string]any, error)
}
