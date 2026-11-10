package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkXML interface {
	smvgo.IModel
	final()
}

type skXML struct {
	id string
}

func (sXML skXML) Id() string {
	return sXML.id
}

func (sXML skXML) Clone() smvgo.IModel {
	return skXML{
		id: sXML.id,
	}
}

func (sXML skXML) ToMap() map[string]any {
	return map[string]any{"-ID": sXML.id}
}

func (sXML skXML) final() {
}

func NewSkXML(id string) SkXML {
	return skXML{
		id: id,
	}
}
