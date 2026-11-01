package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TokensPayloads[T TokenPayload] interface {
	smvgo.IModels[T]
	final()
}

type tokensPayloads struct {
	array []TokenPayload
}

func (tsps *tokensPayloads) Models() []TokenPayload {
	return tsps.array
}

func (tsps *tokensPayloads) SetModels(array []TokenPayload) {
	tsps.array = array
}

func (tsps *tokensPayloads) Clone() smvgo.IModels[TokenPayload] {
	array := tsps.array
	newArray := make([]TokenPayload, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(TokenPayload))
	}
	return &tokensPayloads{array: newArray}
}

func (tsps *tokensPayloads) ToMaps() []map[string]any {
	array := tsps.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (tsps *tokensPayloads) final() {
}

func NewTokensPayloads(array []TokenPayload) TokensPayloads[TokenPayload] {
	return &tokensPayloads{
		array: array,
	}
}
