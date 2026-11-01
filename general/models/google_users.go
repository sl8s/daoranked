package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GoogleUsers[T GoogleUser] interface {
	smvgo.IModels[T]
	final()
}

type googleUsers struct {
	array []GoogleUser
}

func (gUs *googleUsers) Models() []GoogleUser {
	return gUs.array
}

func (gUs *googleUsers) SetModels(array []GoogleUser) {
	gUs.array = array
}

func (gUs *googleUsers) Clone() smvgo.IModels[GoogleUser] {
	array := gUs.array
	newArray := make([]GoogleUser, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(GoogleUser))
	}
	return &googleUsers{array: newArray}
}

func (gUs *googleUsers) ToMaps() []map[string]any {
	array := gUs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (gUs *googleUsers) final() {
}

func NewGoogleUsers(array []GoogleUser) GoogleUsers[GoogleUser] {
	return &googleUsers{
		array: array,
	}
}
