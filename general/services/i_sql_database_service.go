package services

type ISQLDatabaseService interface {
	Exec(query string, m map[string]any) error
	Execs(query string, ms []map[string]any) error
	Row(query string, m map[string]any) (map[string]any, error)
	Rows(query string, m map[string]any) ([]map[string]any, error)
}