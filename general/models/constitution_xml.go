package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ConstitutionXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type constitutionXML struct {
	base     int
	modifier int
}

func (cXML constitutionXML) Id() string {
	return fmt.Sprintf("%d", cXML.base)
}

func (cXML constitutionXML) Base() int {
	return cXML.base
}

func (cXML constitutionXML) Modifier() int {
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

func NewConstitutionXML(base int, modifier int) ConstitutionXML {
	return constitutionXML{
		base:     base,
		modifier: modifier,
	}
}
