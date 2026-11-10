package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type EXML interface {
	smvgo.IModel
	T() string
	UTC() time.Time
	L() string
	LevelDataXML() LevelDataXML
	final()
}

type eXML struct {
	id           string
	t            string
	uTC          time.Time
	l            string
	levelDataXML LevelDataXML
}

func (eqXML eXML) Id() string {
	return eqXML.id
}

func (eqXML eXML) T() string {
	return eqXML.t
}

func (eqXML eXML) UTC() time.Time {
	return eqXML.uTC
}

func (eqXML eXML) L() string {
	return eqXML.l
}

func (eqXML eXML) LevelDataXML() LevelDataXML {
	return eqXML.levelDataXML
}

func (eqXML eXML) Clone() smvgo.IModel {
	return eXML{
		id:           eqXML.id,
		t:            eqXML.t,
		uTC:          eqXML.uTC,
		l:            eqXML.l,
		levelDataXML: eqXML.levelDataXML.Clone().(LevelDataXML),
	}
}

func (eqXML eXML) ToMap() map[string]any {
	return map[string]any{
		"-ID":       eqXML.id,
		"-t":        eqXML.t,
		"-utc":      eqXML.uTC,
		"-L":        eqXML.l,
		"LevelData": eqXML.levelDataXML.ToMap(),
	}
}

func (eqXML eXML) final() {
}

func NewEXML(
	id string,
	t string,
	uTC time.Time,
	l string,
	levelDataXML LevelDataXML) EXML {
	return eXML{
		id:           id,
		t:            t,
		uTC:          uTC,
		l:            l,
		levelDataXML: levelDataXML,
	}
}
