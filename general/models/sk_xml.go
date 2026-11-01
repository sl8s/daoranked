package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkXML interface {
	smvgo.IModel
	IntId() int
	final()
}

type skXML struct {
	id int
}

func (sXML skXML) Id() string {
	return fmt.Sprintf("%d", sXML.id)
}

func (sXML skXML) IntId() int {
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

func NewSkXML(id int) SkXML {
	return skXML{
		id: id,
	}
}
