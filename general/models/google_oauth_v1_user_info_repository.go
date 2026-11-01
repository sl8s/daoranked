package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type GoogleOAuthV1UserInfoRepository[T GoogleOAuthV1UserInfo, Y GoogleOAuthsV1UserInfo[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type googleOAuthV1UserInfoRepository struct {
}

func (gOAVUIR *googleOAuthV1UserInfoRepository) Dispose() {
}

func (gOAVUIR *googleOAuthV1UserInfoRepository) FromMap(m map[string]any) GoogleOAuthV1UserInfo {
	return googleOAuthV1UserInfo{
		id:            smvgo.GetSafeValue[string](m, "id", ""),
		email:         smvgo.GetSafeValue[string](m, "email", ""),
		verifiedEmail: smvgo.GetSafeValue[bool](m, "verified_email", false),
		name:          smvgo.GetSafeValue[string](m, "name", ""),
		givenName:     smvgo.GetSafeValue[string](m, "given_name", ""),
		familyName:    smvgo.GetSafeValue[string](m, "family_name", ""),
		picture:       smvgo.GetSafeValue[string](m, "picture", ""),
	}
}

func (gOAVUIR *googleOAuthV1UserInfoRepository) FromMaps(ms []map[string]any) GoogleOAuthsV1UserInfo[GoogleOAuthV1UserInfo] {
	array := make([]GoogleOAuthV1UserInfo, 0, len(ms))
	for _, m := range ms {
		array = append(array, gOAVUIR.FromMap(m))
	}
	return &googleOAuthsV1UserInfo{array: array}
}

func (gOAVUIR *googleOAuthV1UserInfoRepository) final() {
}

func NewGoogleOAuthV1UserInfoRepository() GoogleOAuthV1UserInfoRepository[GoogleOAuthV1UserInfo, GoogleOAuthsV1UserInfo[GoogleOAuthV1UserInfo]] {
	return &googleOAuthV1UserInfoRepository{}
}
