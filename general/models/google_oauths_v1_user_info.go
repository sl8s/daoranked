package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GoogleOAuthsV1UserInfo[T GoogleOAuthV1UserInfo] interface {
	smvgo.IModels[T]
	final()
}

type googleOAuthsV1UserInfo struct {
	array []GoogleOAuthV1UserInfo
}

func (gOAsVUI *googleOAuthsV1UserInfo) Models() []GoogleOAuthV1UserInfo {
	return gOAsVUI.array
}

func (gOAsVUI *googleOAuthsV1UserInfo) SetModels(array []GoogleOAuthV1UserInfo) {
	gOAsVUI.array = array
}

func (gOAsVUI *googleOAuthsV1UserInfo) Clone() smvgo.IModels[GoogleOAuthV1UserInfo] {
	array := gOAsVUI.array
	newArray := make([]GoogleOAuthV1UserInfo, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(GoogleOAuthV1UserInfo))
	}
	return &googleOAuthsV1UserInfo{array: newArray}
}

func (gOAsVUI *googleOAuthsV1UserInfo) ToMaps() []map[string]any {
	array := gOAsVUI.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (gOAsVUI *googleOAuthsV1UserInfo) final() {
}

func NewGoogleOAuthsV1UserInfo(array []GoogleOAuthV1UserInfo) GoogleOAuthsV1UserInfo[GoogleOAuthV1UserInfo] {
	return &googleOAuthsV1UserInfo{
		array: array,
	}
}
