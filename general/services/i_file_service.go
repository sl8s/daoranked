package services

type IFileService interface {
	GetBytes(filename string) ([]byte, error)
	ReadString(filename string) (string, error)
	ReadJSON(filename string) (map[string]any, error)
	ReadJSONs(filename string) ([]map[string]any, error)
	ReadXML(filename string) (map[string]any, error)
	AppendString(filename string, str string) error
	WriteJSON(filename string, m map[string]any) error
	WriteJSONs(filename string, ms []map[string]any) error
}
