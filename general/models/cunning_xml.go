package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CunningXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type cunningXML struct {
	base     string
	modifier string
}

func (cXML cunningXML) Id() string {
	return cXML.base
}

func (cXML cunningXML) Base() string {
	return cXML.base
}

func (cXML cunningXML) Modifier() string {
	return cXML.modifier
}

func (cXML cunningXML) Clone() smvgo.IModel {
	return cunningXML{
		base:     cXML.base,
		modifier: cXML.modifier,
	}
}

func (cXML cunningXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     cXML.base,
		"-Modifier": cXML.modifier,
	}
}

func (cXML cunningXML) final() {
}

func NewCunningXML(base string, modifier string) CunningXML {
	return cunningXML{
		base:     base,
		modifier: modifier,
	}
}
