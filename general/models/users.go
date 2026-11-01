package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Users[T User] interface {
	smvgo.IModels[T]
	final()
}

type users struct {
	array []User
}

func (us *users) Models() []User {
	return us.array
}

func (us *users) SetModels(array []User) {
	us.array = array
}

func (us *users) Clone() smvgo.IModels[User] {
	array := us.array
	newArray := make([]User, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(User))
	}
	return &users{array: newArray}
}

func (us *users) ToMaps() []map[string]any {
	array := us.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (us *users) final() {
}

func NewUsers(array []User) Users[User] {
	return &users{
		array: array,
	}
}
