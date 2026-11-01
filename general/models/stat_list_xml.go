package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type StatListXML interface {
	smvgo.IModel
	StrengthXML() StrengthXML
	DexterityXML() DexterityXML
	WillpowerXML() WillpowerXML
	MagicXML() MagicXML
	CunningXML() CunningXML
	ConstitutionXML() ConstitutionXML
	final()
}

type statListXML struct {
	strengthXML     StrengthXML
	dexterityXML    DexterityXML
	willpowerXML    WillpowerXML
	magicXML        MagicXML
	cunningXML      CunningXML
	constitutionXML ConstitutionXML
}

func (sLXML statListXML) Id() string {
	return ""
}

func (sLXML statListXML) StrengthXML() StrengthXML {
	return sLXML.strengthXML
}

func (sLXML statListXML) DexterityXML() DexterityXML {
	return sLXML.dexterityXML
}

func (sLXML statListXML) WillpowerXML() WillpowerXML {
	return sLXML.willpowerXML
}

func (sLXML statListXML) MagicXML() MagicXML {
	return sLXML.magicXML
}

func (sLXML statListXML) CunningXML() CunningXML {
	return sLXML.cunningXML
}

func (sLXML statListXML) ConstitutionXML() ConstitutionXML {
	return sLXML.constitutionXML
}

func (sLXML statListXML) Clone() smvgo.IModel {
	return statListXML{
		strengthXML:     sLXML.strengthXML.Clone().(StrengthXML),
		dexterityXML:    sLXML.dexterityXML.Clone().(DexterityXML),
		willpowerXML:    sLXML.willpowerXML.Clone().(WillpowerXML),
		magicXML:        sLXML.magicXML.Clone().(MagicXML),
		cunningXML:      sLXML.cunningXML.Clone().(CunningXML),
		constitutionXML: sLXML.constitutionXML.Clone().(ConstitutionXML),
	}
}

func (sLXML statListXML) ToMap() map[string]any {
	return map[string]any{
		"Strength":     sLXML.strengthXML.ToMap(),
		"Dexterity":    sLXML.dexterityXML.ToMap(),
		"Willpower":    sLXML.willpowerXML.ToMap(),
		"Magic":        sLXML.magicXML.ToMap(),
		"Cunning":      sLXML.cunningXML.ToMap(),
		"Constitution": sLXML.constitutionXML.ToMap(),
	}
}

func (sLXML statListXML) final() {
}

func NewStatListXML(
	strengthXML StrengthXML,
	dexterityXML DexterityXML,
	willpowerXML WillpowerXML,
	magicXML MagicXML,
	cunningXML CunningXML,
	constitutionXML ConstitutionXML) StatListXML {
	return statListXML{
		strengthXML:     strengthXML,
		dexterityXML:    dexterityXML,
		willpowerXML:    willpowerXML,
		magicXML:        magicXML,
		cunningXML:      cunningXML,
		constitutionXML: constitutionXML,
	}
}
