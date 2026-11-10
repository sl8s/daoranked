package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalXML interface {
	smvgo.IModel
	final()
}

type talXML struct {
	id string
}

func (tXML talXML) Id() string {
	return tXML.id
}

func (tXML talXML) Clone() smvgo.IModel {
	return talXML{
		id: tXML.id,
	}
}

func (tXML talXML) ToMap() map[string]any {
	return map[string]any{"-ID": tXML.id}
}

func (tXML talXML) final() {
}

func NewTalXML(id string) TalXML {
	return talXML{
		id: id,
	}
}
