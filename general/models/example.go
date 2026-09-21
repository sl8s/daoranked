package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Example interface {
	smvgo.IModel
	final()
}

type example struct {
	id string
}

func (e example) Id() string {
	return e.id
}

func (e example) Clone() smvgo.IModel {
	return example{
		id: e.id,
	}
}

func (e example) ToMap() map[string]any {
	return map[string]any{"id": e.id}
}

func (e example) final() {
}

func NewExample(id string) Example {
	return example{
		id: id,
	}
}
