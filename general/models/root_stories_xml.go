package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type RootStoriesXML[T RootStoryXML] interface {
	smvgo.IModels[T]
	final()
}

type rootStoriesXML struct {
	array []RootStoryXML
}

func (rSsXML *rootStoriesXML) Models() []RootStoryXML {
	return rSsXML.array
}

func (rSsXML *rootStoriesXML) SetModels(array []RootStoryXML) {
	rSsXML.array = array
}

func (rSsXML *rootStoriesXML) Clone() smvgo.IModels[RootStoryXML] {
	array := rSsXML.array
	newArray := make([]RootStoryXML, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(RootStoryXML))
	}
	return &rootStoriesXML{array: newArray}
}

func (rSsXML *rootStoriesXML) ToMaps() []map[string]any {
	array := rSsXML.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (rSsXML *rootStoriesXML) final() {
}

func NewRootStoriesXML(array []RootStoryXML) RootStoriesXML[RootStoryXML] {
	return &rootStoriesXML{
		array: array,
	}
}
