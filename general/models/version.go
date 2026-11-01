package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Version interface {
	smvgo.IModel
	Str() string
	final()
}

type version struct {
	str string
}

func (v version) Id() string {
	return v.str
}

func (v version) Str() string {
	return v.str
}

func (v version) Clone() smvgo.IModel {
	return version{
		str: v.str,
	}
}

func (v version) ToMap() map[string]any {
	return map[string]any{"version": v.str}
}

func (v version) final() {
}

func NewVersion(str string) Version {
	return version{
		str: str,
	}
}
