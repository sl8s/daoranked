package services

import (
	"context"
	"io"
)

type IService interface {
	GenerateFromPattern(source string, pattern string) (string, error)
	HasMatchedFromIdAndPattern(source string, id string, pattern string) (bool, error)
	Encode(source string, payload map[string]any) (string, error)
	Decode(source string, token string) (map[string]any, error)
	GetBytes(source string, filename string) ([]byte, error)
	GetBytesFromReader(source string, reader io.Reader) ([]byte, error)
	AppendString(source string, filename string, str string) error
	ReadString(source string, filename string) (string, error)
	WriteJSON(source string, filename string, m map[string]any) error
	ReadJSON(source string, filename string) (map[string]any, error)
	WriteJSONs(source string, filename string, ms []map[string]any) error
	ReadJSONs(source string, filename string) ([]map[string]any, error)
	ReadXML(source string, filename string) (map[string]any, error)
	ReadXMLFromReader(source string, reader io.Reader) (map[string]any, error)
	GenerateFromVersion(source string, version string) (string, error)
	CheckVersionFromStrUUID(source string, strUUID string) (string, error)
	Exec(source string, query string, args []any) error
	Row(source string, query string, args []any) (map[string]any, error)
	Execs(source string, query string, argss [][]any) error
	Rows(source string, query string, args []any) ([]map[string]any, error)
	ExecContext(source string, ctx context.Context, query string, args []any) error
	RowContext(source string, ctx context.Context, query string, args []any) (map[string]any, error)
	ExecsContext(source string, ctx context.Context, query string, argss [][]any) error
	RowsContext(source string, ctx context.Context, query string, args []any) ([]map[string]any, error)
	Get(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error)
	GetImage(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error)
	PostFileAppWrite(source string, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte) (map[string]any, error)
	Delete(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]any, error)
	Post(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]any, error)
}
