package services

type IFileService interface {
	ReadString(filename string) (string, error)
	ReadJSON(filename string) (map[string]any, error)
	ReadJSONs(filename string) ([]map[string]any, error)
	WriteString(filename string, str string) error
	WriteJSON(filename string, json map[string]any) error
	WriteJSONs(filename string, jsons []map[string]any) error
}
