package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type MagicXML interface {
	smvgo.IModel
	Base() string
	Modifier() string
	final()
}

type magicXML struct {
	base     string
	modifier string
}

func (mXML magicXML) Id() string {
	return mXML.base
}

func (mXML magicXML) Base() string {
	return mXML.base
}

func (mXML magicXML) Modifier() string {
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

func NewMagicXML(base string, modifier string) MagicXML {
	return magicXML{
		base:     base,
		modifier: modifier,
	}
}
