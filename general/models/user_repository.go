package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type UserRepository[T User, Y Users[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type userRepository struct {
}

func (uR *userRepository) Dispose() {
}

func (uR *userRepository) FromMap(m map[string]any) User {
	return user{
		id:        smvgo.GetSafeValue[string](m, "id", ""),
		createdAt: smvgo.GetSafeValue[time.Time](m, "created_at", utilities.GetDefaultTime()),
		name:      smvgo.GetSafeValue[string](m, "name", ""),
		typeOAuth: smvgo.GetSafeValue[string](m, "type_oauth", ""),
	}
}

func (uR *userRepository) FromMaps(ms []map[string]any) Users[User] {
	array := make([]User, 0, len(ms))
	for _, m := range ms {
		array = append(array, uR.FromMap(m))
	}
	return &users{array: array}
}

func (uR *userRepository) final() {
}

func NewUserRepository() UserRepository[User, Users[User]] {
	return &userRepository{}
}
