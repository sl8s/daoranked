package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type WillpowerXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type willpowerXML struct {
	base     int
	modifier int
}

func (wXML willpowerXML) Id() string {
	return fmt.Sprintf("%d", wXML.base)
}

func (wXML willpowerXML) Base() int {
	return wXML.base
}

func (wXML willpowerXML) Modifier() int {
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

func NewWillpowerXML(base int, modifier int) WillpowerXML {
	return willpowerXML{
		base:     base,
		modifier: modifier,
	}
}
