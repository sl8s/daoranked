package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Token interface {
	smvgo.IModel
	Str() string
	final()
}

type token struct {
	str string
}

func (t token) Id() string {
	return t.str
}

func (t token) Str() string {
	return t.str
}

func (t token) Clone() smvgo.IModel {
	return token{
		str: t.str,
	}
}

func (t token) ToMap() map[string]any {
	return map[string]any{"token": t.str}
}

func (t token) final() {
}

func NewToken(str string) Token {
	return token{
		str: str,
	}
}
