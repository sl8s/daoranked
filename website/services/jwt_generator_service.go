package services

import (
	"fmt"
	"general/services"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type jWTGeneratorService struct {
	secretKey string
}

var instanceJWTGeneratorService *jWTGeneratorService

func (jWTGS *jWTGeneratorService) Generate(source string, data map[string]any) (map[string]any, error) {
	qJWT, existsJWT := data["jwt"]
	if !existsJWT {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key jwt in the data: %v", data),
		)
	}
	mapJWT, existsMapJWT := qJWT.(map[string]any)
	if !existsMapJWT {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) qJWT",
		)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(mapJWT))
	tokenString, errorSignedString := token.SignedString([]byte(jWTGS.secretKey))
	if errorSignedString != nil {
		return nil, errorSignedString
	}
	return map[string]any{
		"jwt": map[string]any{"token": tokenString},
	}, nil
}

func (jWTGS *jWTGeneratorService) Check(source string, data map[string]any) (map[string]any, error) {
	qJWT, existsJWT := data["jwt"]
	if !existsJWT {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key jwt in the data: %v", data),
		)
	}
	mapJWT, existsMapJWT := qJWT.(map[string]any)
	if !existsMapJWT {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) qJWT",
		)
	}
	token, existsToken := mapJWT["token"]
	if !existsToken {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key token in the mapJWT: %v", mapJWT),
		)
	}
	strToken, existsStrToken := token.(string)
	if !existsStrToken {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) token",
		)
	}
	parsedToken, errorParse := jwt.Parse(strToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jWTGS.secretKey), nil
	})
	if errorParse != nil {
		return nil, errorParse
	}
	if !parsedToken.Valid {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.UserByEnumGuilty(),
			"token is invalid or expired",
		)
	}
	mapClaims, existsMapClaims := parsedToken.Claims.(jwt.MapClaims)
	if !existsMapClaims {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists jwt.MapClaims (type data) mapClaims",
		)
	}
	return map[string]any{"jwt": map[string]any(mapClaims)}, nil
}

func InitToJWTGeneratorServiceFromSecretKey(secretKey string) error {
	if instanceJWTGeneratorService != nil {
		return smvgo.NewLocalError(
			"InitToJWTGeneratorServiceFromSecretKey",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTGeneratorService != nul. Please not call func InitToJWTGeneratorServiceFromSecretKey",
		)
	}
	instanceJWTGeneratorService = &jWTGeneratorService{
		secretKey: secretKey,
	}
	return nil
}

func DisposeToJWTGeneratorService() error {
	if instanceJWTGeneratorService == nil {
		return smvgo.NewLocalError(
			"DisposeToJWTGeneratorService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTGeneratorService == nil. Please call func InitToJWTGeneratorServiceFromSecretKey before call func DisposeToJWTGeneratorService",
		)
	}
	instanceJWTGeneratorService.secretKey = ""
	return nil
}

func InstanceJWTGeneratorService() (services.IGeneratorService, error) {
	if instanceJWTGeneratorService == nil {
		return nil, smvgo.NewLocalError(
			"InstanceJWTGeneratorService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTGeneratorService == nil. Please call func InitToJWTGeneratorServiceFromSecretKey before call func InstanceJWTGeneratorService",
		)
	}
	return instanceJWTGeneratorService, nil
}
