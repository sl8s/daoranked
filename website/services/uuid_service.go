package services

import (
	"fmt"
	"general/services"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"uuid"
)

type uUIDService struct {
}

var instanceUUIDService = uUIDService{}

func (uUIDS uUIDService) GenerateFromVersion(source string, version string) (string, error) {
	if version == "4" {
		return uuid.NewV4().String(), nil
	}
	if version == "7" {
		return uuid.NewV7().String(), nil
	}
	return "", smvgo.NewLocalError(
		source,
		smvgo.DeveloperByEnumGuilty(),
		fmt.Sprintf("version does not exist: %s", version),
	)
}

func (uUIDS uUIDService) CheckVersionFromStrUUID(source string, strUUID string) (string, error) {
	parsed, errorParse := uuid.Parse(strUUID)
	if errorParse != nil {
		return "", errorParse
	}
	if parsed[6]>>4 == 4 {
		return "4", nil
	}
	if parsed[6]>>4 == 7 {
		return "7", nil
	}
	return "unknown", nil
}

func InstanceUUIDService() services.IUUIDService {
	return instanceUUIDService
}
