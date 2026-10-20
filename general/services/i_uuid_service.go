package services

type IUUIDService interface {
	GenerateFromVersion(source string, version string) (string, error)
	CheckVersionFromStrUUID(source string, strUUID string) (string, error)
}
