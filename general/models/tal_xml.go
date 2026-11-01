package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalXML interface {
	smvgo.IModel
	IntId() int
	final()
}

type talXML struct {
	id int
}

func (tXML talXML) Id() string {
	return fmt.Sprintf("%d", tXML.id)
}

func (tXML talXML) IntId() int {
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

func NewTalXML(id int) TalXML {
	return talXML{
		id: id,
	}
}
