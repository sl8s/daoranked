package services

import (
	"fmt"
	"general/services"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"github.com/zach-klippenstein/goregen"
	"regexp"
)

type randomGeneratorService struct {
}

var instanceRandomGeneratorService = randomGeneratorService{}

func (rGS randomGeneratorService) Generate(source string, data map[string]any) (map[string]any, error) {
	random, existsRandom := data["random"]
	if !existsRandom {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key random in the data: %v", data),
		)
	}
	mapRandom, existsMapRandom := random.(map[string]any)
	if !existsMapRandom {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) random",
		)
	}
	pattern, existsPattern := mapRandom["pattern"]
	if !existsPattern {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key pattern in the mapRandom: %v", mapRandom),
		)
	}
	strPattern, existsStrPattern := pattern.(string)
	if !existsStrPattern {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) pattern",
		)
	}
	generatedStr, errorGenerateStr := regen.Generate(strPattern)
	if errorGenerateStr != nil {
		return nil, errorGenerateStr
	}
	return map[string]any{
		"random": map[string]any{
			"id":      generatedStr,
			"pattern": strPattern,
		},
	}, nil
}

func (rGS randomGeneratorService) Check(source string, data map[string]any) (map[string]any, error) {
	random, existsRandom := data["random"]
	if !existsRandom {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key random in the data: %v", data),
		)
	}
	mapRandom, existsMapRandom := random.(map[string]any)
	if !existsMapRandom {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) random",
		)
	}
	id, existsId := mapRandom["id"]
	if !existsId {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key id in the mapRandom: %v", mapRandom),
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
	pattern, existsPattern := mapRandom["pattern"]
	if !existsPattern {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key pattern in the mapRandom: %v", mapRandom),
		)
	}
	strPattern, existsStrPattern := pattern.(string)
	if !existsStrPattern {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) pattern",
		)
	}
	hasMatched, errorMatche := regexp.MatchString(strPattern, strId)
	if errorMatche != nil {
		return nil, errorMatche
	}
	return map[string]any{
		"random": map[string]any{
			"has_matched": hasMatched,
			"pattern":     strPattern,
		},
	}, nil
}

func InstanceRandomGeneratorService() services.IGeneratorService {
	return instanceRandomGeneratorService
}
