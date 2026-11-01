package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type StrengthXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type strengthXML struct {
	base     int
	modifier int
}

func (sXML strengthXML) Id() string {
	return fmt.Sprintf("%d", sXML.base)
}

func (sXML strengthXML) Base() int {
	return sXML.base
}

func (sXML strengthXML) Modifier() int {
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

func NewStrengthXML(base int, modifier int) StrengthXML {
	return strengthXML{
		base:     base,
		modifier: modifier,
	}
}
