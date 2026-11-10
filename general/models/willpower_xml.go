package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type WillpowerXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type willpowerXML struct {
	base     string
	modifier string
}

func (wXML willpowerXML) Id() string {
	return wXML.base
}

func (wXML willpowerXML) Base() string {
	return wXML.base
}

func (wXML willpowerXML) Modifier() string {
	return wXML.modifier
}

func (wXML willpowerXML) Clone() smvgo.IModel {
	return willpowerXML{
		base:     wXML.base,
		modifier: wXML.modifier,
	}
}

func (wXML willpowerXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     wXML.base,
		"-Modifier": wXML.modifier,
	}
}

func (wXML willpowerXML) final() {
}

func NewWillpowerXML(base string, modifier string) WillpowerXML {
	return willpowerXML{
		base:     base,
		modifier: modifier,
	}
}
