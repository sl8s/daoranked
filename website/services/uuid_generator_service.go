package services

import (
	"fmt"
	"general/services"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"uuid"
)

type uUIDGeneratorService struct {
}

var instanceUUIDGeneratorService = uUIDGeneratorService{}

func (uUIDGS uUIDGeneratorService) Generate(source string, data map[string]any) (map[string]any, error) {
	qUUID, existsUUID := data["uuid"]
	if !existsUUID {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key uuid in the data: %v", data),
		)
	}
	mapUUID, existsMapUUID := qUUID.(map[string]any)
	if !existsMapUUID {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) qUUID",
		)
	}
	version, existsVersion := mapUUID["version"]
	if !existsVersion {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key version in the mapUUID: %v", mapUUID),
		)
	}
	strVersion, existsStrVersion := version.(string)
	if !existsStrVersion {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) version",
		)
	}
	if strVersion == "4" {
		return map[string]any{"uuid": map[string]any{"id": uuid.NewV4().String()}}, nil
	}
	if strVersion == "7" {
		return map[string]any{"uuid": map[string]any{"id": uuid.NewV7().String()}}, nil
	}
	return nil, smvgo.NewLocalError(
		source,
		smvgo.DeveloperByEnumGuilty(),
		fmt.Sprintf("version does not exist: %s", strVersion),
	)
}

func (uUIDGS uUIDGeneratorService) Check(source string, data map[string]any) (map[string]any, error) {
	qUUID, existsUUID := data["uuid"]
	if !existsUUID {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key uuid in the data: %v", data),
		)
	}
	mapUUID, existsMapUUID := qUUID.(map[string]any)
	if !existsMapUUID {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) qUUID",
		)
	}
	id, existsId := mapUUID["id"]
	if !existsId {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key id in the mapUUID: %v", mapUUID),
		)
	}
	strId, existsStrId := id.(string)
	if !existsStrId {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) id",
		)
	}
	parsed, errorParse := uuid.Parse(strId)
	if errorParse != nil {
		return nil, errorParse
	}
	if parsed[6]>>4 == 4 {
		return map[string]any{
			"uuid": map[string]any{
				"version": "4",
			},
		}, nil
	}
	if parsed[6]>>4 == 7 {
		return map[string]any{
			"uuid": map[string]any{
				"version": "7",
			},
		}, nil
	}
	return map[string]any{
		"uuid": map[string]any{
			"version": "unknown",
		},
	}, nil
}

func InstanceUUIDGeneratorService() services.IGeneratorService {
	return instanceUUIDGeneratorService
}
