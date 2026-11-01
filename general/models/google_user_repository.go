package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type GoogleUserRepository[T GoogleUser, Y GoogleUsers[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type googleUserRepository struct {
}

func (gUR *googleUserRepository) Dispose() {
}

func (gUR *googleUserRepository) FromMap(m map[string]any) GoogleUser {
	return googleUser{
		id:        smvgo.GetSafeValue[string](m, "id", ""),
		userId:    smvgo.GetSafeValue[string](m, "user_id", ""),
		createdAt: smvgo.GetSafeValue[time.Time](m, "created_at", utilities.GetDefaultTime()),
		email:     smvgo.GetSafeValue[string](m, "email", ""),
	}
}

func (gUR *googleUserRepository) FromMaps(ms []map[string]any) GoogleUsers[GoogleUser] {
	array := make([]GoogleUser, 0, len(ms))
	for _, m := range ms {
		array = append(array, gUR.FromMap(m))
	}
	return &googleUsers{array: array}
}

func (gUR *googleUserRepository) final() {
}

func NewGoogleUserRepository() GoogleUserRepository[GoogleUser, GoogleUsers[GoogleUser]] {
	return &googleUserRepository{}
}
