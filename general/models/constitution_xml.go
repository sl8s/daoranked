package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ConstitutionXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type constitutionXML struct {
	base     string
	modifier string
}

func (cXML constitutionXML) Id() string {
	return cXML.base
}

func (cXML constitutionXML) Base() string {
	return cXML.base
}

func (cXML constitutionXML) Modifier() string {
	return cXML.modifier
}

func (cXML constitutionXML) Clone() smvgo.IModel {
	return constitutionXML{
		base:     cXML.base,
		modifier: cXML.modifier,
	}
}

func (cXML constitutionXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     cXML.base,
		"-Modifier": cXML.modifier,
	}
}

func (cXML constitutionXML) final() {
}

func NewConstitutionXML(base string, modifier string) ConstitutionXML {
	return constitutionXML{
		base:     base,
		modifier: modifier,
	}
}
