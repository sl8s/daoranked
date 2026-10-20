package services

type IOSFileService interface {
	GetBytes(source string, filename string) ([]byte, error)
	ReadString(source string, filename string) (string, error)
	ReadJSON(source string, filename string) (map[string]any, error)
	ReadJSONs(source string, filename string) ([]map[string]any, error)
	ReadXML(source string, filename string) (map[string]any, error)
	AppendString(source string, filename string, str string) error
	WriteJSON(source string, filename string, m map[string]any) error
	WriteJSONs(source string, filename string, ms []map[string]any) error
}
