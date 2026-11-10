package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type StrengthXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type strengthXML struct {
	base     string
	modifier string
}

func (sXML strengthXML) Id() string {
	return sXML.base
}

func (sXML strengthXML) Base() string {
	return sXML.base
}

func (sXML strengthXML) Modifier() string {
	return sXML.modifier
}

func (sXML strengthXML) Clone() smvgo.IModel {
	return strengthXML{
		base:     sXML.base,
		modifier: sXML.modifier,
	}
}

func (sXML strengthXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     sXML.base,
		"-Modifier": sXML.modifier,
	}
}

func (sXML strengthXML) final() {
}

func NewStrengthXML(base string, modifier string) StrengthXML {
	return strengthXML{
		base:     base,
		modifier: modifier,
	}
}
