package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Versions[T Version] interface {
	smvgo.IModels[T]
	final()
}

type versions struct {
	array []Version
}

func (vs *versions) Models() []Version {
	return vs.array
}

func (vs *versions) SetModels(array []Version) {
	vs.array = array
}

func (vs *versions) Clone() smvgo.IModels[Version] {
	array := vs.array
	newArray := make([]Version, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Version))
	}
	return &versions{array: newArray}
}

func (vs *versions) ToMaps() []map[string]any {
	array := vs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (vs *versions) final() {
}

func NewVersions(array []Version) Versions[Version] {
	return &versions{
		array: array,
	}
}
