package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Id interface {
	smvgo.IModel
	Str() string
	final()
}

type id struct {
	str string
}

func (i id) Id() string {
	return i.str
}

func (i id) Str() string {
	return i.str
}

func (i id) Clone() smvgo.IModel {
	return id{
		str: i.str,
	}
}

func (i id) ToMap() map[string]any {
	return map[string]any{"id": i.str}
}

func (i id) final() {
}

func NewId(str string) Id {
	return id{
		str: str,
	}
}
