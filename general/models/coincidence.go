package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Coincidence interface {
	smvgo.IModel
	HasMatched() bool
	final()
}

type coincidence struct {
	hasMatched bool
}

func (c coincidence) Id() string {
	return fmt.Sprintf("%t", c.hasMatched)
}

func (c coincidence) HasMatched() bool {
	return c.hasMatched
}

func (c coincidence) Clone() smvgo.IModel {
	return coincidence{
		hasMatched: c.hasMatched,
	}
}

func (c coincidence) ToMap() map[string]any {
	return map[string]any{"has_matched": c.hasMatched}
}

func (c coincidence) final() {
}

func NewCoincidence(hasMatched bool) Coincidence {
	return coincidence{
		hasMatched: hasMatched,
	}
}
