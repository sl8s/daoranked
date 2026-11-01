package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Tokens[T Token] interface {
	smvgo.IModels[T]
	final()
}

type tokens struct {
	array []Token
}

func (ts *tokens) Models() []Token {
	return ts.array
}

func (ts *tokens) SetModels(array []Token) {
	ts.array = array
}

func (ts *tokens) Clone() smvgo.IModels[Token] {
	array := ts.array
	newArray := make([]Token, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Token))
	}
	return &tokens{array: newArray}
}

func (ts *tokens) ToMaps() []map[string]any {
	array := ts.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ts *tokens) final() {
}

func NewTokens(array []Token) Tokens[Token] {
	return &tokens{
		array: array,
	}
}
