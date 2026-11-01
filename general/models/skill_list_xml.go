package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkillListXML interface {
	smvgo.IModel
	SksXML() SksXML[SkXML]
	final()
}

type skillListXML struct {
	sksXML SksXML[SkXML]
}

func (sLXML skillListXML) Id() string {
	return ""
}

func (sLXML skillListXML) SksXML() SksXML[SkXML] {
	return sLXML.sksXML
}

func (sLXML skillListXML) Clone() smvgo.IModel {
	return skillListXML{
		sksXML: sLXML.sksXML.Clone().(SksXML[SkXML]),
	}
}

func (sLXML skillListXML) ToMap() map[string]any {
	return map[string]any{
		"Sk": sLXML.sksXML.ToMaps(),
	}
}

func (sLXML skillListXML) final() {
}

func NewSkillListXML(sksXML SksXML[SkXML]) SkillListXML {
	return skillListXML{
		sksXML: sksXML,
	}
}
