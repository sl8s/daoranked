package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalentListXML interface {
	smvgo.IModel
	TalsXML() TalsXML[TalXML]
	final()
}

type talentListXML struct {
	talsXML TalsXML[TalXML]
}

func (tLXML talentListXML) Id() string {
	return ""
}

func (tLXML talentListXML) TalsXML() TalsXML[TalXML] {
	return tLXML.talsXML
}

func (tLXML talentListXML) Clone() smvgo.IModel {
	return talentListXML{
		talsXML: tLXML.talsXML.Clone().(TalsXML[TalXML]),
	}
}

func (tLXML talentListXML) ToMap() map[string]any {
	return map[string]any{
		"Tal": tLXML.talsXML.ToMaps(),
	}
}

func (tLXML talentListXML) final() {
}

func NewTalentListXML(talsXML TalsXML[TalXML]) TalentListXML {
	return talentListXML{
		talsXML: talsXML,
	}
}
