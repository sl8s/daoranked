package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type DexterityXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type dexterityXML struct {
	base     int
	modifier int
}

func (dXML dexterityXML) Id() string {
	return fmt.Sprintf("%d", dXML.base)
}

func (dXML dexterityXML) Base() int {
	return dXML.base
}

func (dXML dexterityXML) Modifier() int {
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

func NewDexterityXML(base int, modifier int) DexterityXML {
	return dexterityXML{
		base:     base,
		modifier: modifier,
	}
}
