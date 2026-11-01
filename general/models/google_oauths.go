package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GoogleOAuths[T GoogleOAuth] interface {
	smvgo.IModels[T]
	final()
}

type googleOAuths struct {
	array []GoogleOAuth
}

func (gOAs *googleOAuths) Models() []GoogleOAuth {
	return gOAs.array
}

func (gOAs *googleOAuths) SetModels(array []GoogleOAuth) {
	gOAs.array = array
}

func (gOAs *googleOAuths) Clone() smvgo.IModels[GoogleOAuth] {
	array := gOAs.array
	newArray := make([]GoogleOAuth, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(GoogleOAuth))
	}
	return &googleOAuths{array: newArray}
}

func (gOAs *googleOAuths) ToMaps() []map[string]any {
	array := gOAs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (gOAs *googleOAuths) final() {
}

func NewGoogleOAuths(array []GoogleOAuth) GoogleOAuths[GoogleOAuth] {
	return &googleOAuths{
		array: array,
	}
}
