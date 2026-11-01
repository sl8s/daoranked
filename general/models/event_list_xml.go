package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EventListXML interface {
	smvgo.IModel
	EsXML() EsXML[EXML]
	final()
}

type eventListXML struct {
	esXML EsXML[EXML]
}

func (eLXML eventListXML) Id() string {
	return ""
}

func (eLXML eventListXML) EsXML() EsXML[EXML] {
	return eLXML.esXML
}

func (eLXML eventListXML) Clone() smvgo.IModel {
	return eventListXML{
		esXML: eLXML.esXML.Clone().(EsXML[EXML]),
	}
}

func (eLXML eventListXML) ToMap() map[string]any {
	return map[string]any{
		"e": eLXML.esXML.ToMaps(),
	}
}

func (eLXML eventListXML) final() {
}

func NewEventListXML(esXML EsXML[EXML]) EventListXML {
	return eventListXML{
		esXML: esXML,
	}
}
