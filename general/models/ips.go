package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type IPs[T IP] interface {
	smvgo.IModels[T]
	final()
}

type iPs struct {
	array []IP
}

func (is *iPs) Models() []IP {
	return is.array
}

func (is *iPs) SetModels(array []IP) {
	is.array = array
}

func (is *iPs) Clone() smvgo.IModels[IP] {
	array := is.array
	newArray := make([]IP, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(IP))
	}
	return &iPs{array: newArray}
}

func (is *iPs) ToMaps() []map[string]any {
	array := is.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (is *iPs) final() {
}

func NewIPs(array []IP) IPs[IP] {
	return &iPs{
		array: array,
	}
}
