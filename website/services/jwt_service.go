package services

import (
	"fmt"
	"general/services"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type jWTService struct {
	secretKey string
}

var instanceJWTService *jWTService

func (jWTS *jWTService) Encode(source string, payload map[string]any) (string, error) {
	if len(payload) <= 0 {
		return "", smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("payload is empty: %v", payload),
		)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	tokenString, errorSignedString := token.SignedString([]byte(jWTS.secretKey))
	if errorSignedString != nil {
		return "", errorSignedString
	}
	return tokenString, nil
}

func (jWTS *jWTService) Decode(source string, token string) (map[string]any, error) {
	if token == "" {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("token is empty: %s", token),
		)
	}
	parsedToken, errorParse := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(jWTS.secretKey), nil
	})
	if errorParse != nil {
		return nil, errorParse
	}
	if !(parsedToken.Valid) {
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
	return map[string]any(mapClaims), nil
}

func InitToJWTServiceFromSecretKey(secretKey string) error {
	if instanceJWTService != nil {
		return smvgo.NewLocalError(
			"InitToJWTServiceFromSecretKey",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTService != nul. Please not call func InitToJWTServiceFromSecretKey",
		)
	}
	instanceJWTService = &jWTService{
		secretKey: secretKey,
	}
	return nil
}

func DisposeToJWTService() error {
	if instanceJWTService == nil {
		return smvgo.NewLocalError(
			"DisposeToJWTService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTService == nil. Please call func InitToJWTServiceFromSecretKey before call func DisposeToJWTService",
		)
	}
	instanceJWTService.secretKey = ""
	return nil
}

func InstanceJWTService() (services.IJWTService, error) {
	if instanceJWTService == nil {
		return nil, smvgo.NewLocalError(
			"InstanceJWTService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceJWTService == nil. Please call func InitToJWTServiceFromSecretKey before call func InstanceJWTService",
		)
	}
	return instanceJWTService, nil
}
