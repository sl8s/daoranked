package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

// No add to database
type TokenPayloadRepository[T TokenPayload, Y TokensPayloads[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type tokenPayloadRepository struct {
}

func (tPR *tokenPayloadRepository) Dispose() {
}

func (tPR *tokenPayloadRepository) FromMap(m map[string]any) TokenPayload {
	return tokenPayload{
		userId: smvgo.GetSafeValue[string](m, "user_id", ""),
		userCreatedAt: utilities.DeterminingTheTimeFromLayoutAndAt(
			time.RFC3339Nano,
			smvgo.GetSafeValue[string](m, "user_created_at", ""),
		),
		userName:      smvgo.GetSafeValue[string](m, "user_name", ""),
		userTypeOAuth: smvgo.GetSafeValue[string](m, "user_type_oauth", ""),
		ipIp:          smvgo.GetSafeValue[string](m, "ip_ip", ""),
		iat:           smvgo.GetSafeValue[int](m, "iat", -1),
		exp:           smvgo.GetSafeValue[int](m, "exp", -1),
	}
}

func (tPR *tokenPayloadRepository) FromMaps(ms []map[string]any) TokensPayloads[TokenPayload] {
	array := make([]TokenPayload, 0, len(ms))
	for _, m := range ms {
		array = append(array, tPR.FromMap(m))
	}
	return &tokensPayloads{array: array}
}

func (tPR *tokenPayloadRepository) final() {
}

func NewTokenPayloadRepository() TokenPayloadRepository[TokenPayload, TokensPayloads[TokenPayload]] {
	return &tokenPayloadRepository{}
}
