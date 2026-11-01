package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type TokenRepository[T Token, Y Tokens[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type tokenRepository struct {
}

func (tR *tokenRepository) Dispose() {
}

func (tR *tokenRepository) FromMap(m map[string]any) Token {
	return token{
		str: smvgo.GetSafeValue[string](m, "token", ""),
	}
}

func (tR *tokenRepository) FromMaps(ms []map[string]any) Tokens[Token] {
	array := make([]Token, 0, len(ms))
	for _, m := range ms {
		array = append(array, tR.FromMap(m))
	}
	return &tokens{array: array}
}

func (tR *tokenRepository) final() {
}

func NewTokenRepository() TokenRepository[Token, Tokens[Token]] {
	return &tokenRepository{}
}
