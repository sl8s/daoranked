package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CunningXML interface {
	smvgo.IModel
	Base() int
	Modifier() int
	final()
}

type cunningXML struct {
	base     int
	modifier int
}

func (cXML cunningXML) Id() string {
	return fmt.Sprintf("%d", cXML.base)
}

func (cXML cunningXML) Base() int {
	return cXML.base
}

func (cXML cunningXML) Modifier() int {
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

func NewCunningXML(base int, modifier int) CunningXML {
	return cunningXML{
		base:     base,
		modifier: modifier,
	}
}
