package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type MagicXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type magicXML struct {
	base     int
	modifier int
}

func (mXML magicXML) Id() string {
	return fmt.Sprintf("%d", mXML.base)
}

func (mXML magicXML) Base() int {
	return mXML.base
}

func (mXML magicXML) Modifier() int {
	return mXML.modifier
}

func (mXML magicXML) Clone() smvgo.IModel {
	return magicXML{
		base:     mXML.base,
		modifier: mXML.modifier,
	}
}

func (mXML magicXML) ToMap() map[string]any {
	return map[string]any{
		"-Base":     mXML.base,
		"-Modifier": mXML.modifier,
	}
}

func (mXML magicXML) final() {
}

func NewMagicXML(base int, modifier int) MagicXML {
	return magicXML{
		base:     base,
		modifier: modifier,
	}
}
