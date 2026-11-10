package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type DexterityXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type dexterityXML struct {
	base     string
	modifier string
}

func (dXML dexterityXML) Id() string {
	return dXML.base
}

func (dXML dexterityXML) Base() string {
	return dXML.base
}

func (dXML dexterityXML) Modifier() string {
	return dXML.modifier
}

func (dXML dexterityXML) Clone() smvgo.IModel {
	return dexterityXML{
		base:     dXML.base,
		modifier: dXML.modifier,
	}
}

func (dXML dexterityXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     dXML.base,
		"-Modifier": dXML.modifier,
	}
}

func (dXML dexterityXML) final() {
}

func NewDexterityXML(base string, modifier string) DexterityXML {
	return dexterityXML{
		base:     base,
		modifier: modifier,
	}
}
