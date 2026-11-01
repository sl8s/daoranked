package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type IPRepository[T IP, Y IPs[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type iPRepository struct {
}

func (iR *iPRepository) Dispose() {
}

func (iR *iPRepository) FromMap(m map[string]any) IP {
	return iP{
		userId:    smvgo.GetSafeValue[string](m, "user_id", ""),
		updatedAt: smvgo.GetSafeValue[time.Time](m, "updated_at", utilities.GetDefaultTime()),
		ip:        smvgo.GetSafeValue[string](m, "ip", ""),
	}
}

func (iR *iPRepository) FromMaps(ms []map[string]any) IPs[IP] {
	array := make([]IP, 0, len(ms))
	for _, m := range ms {
		array = append(array, iR.FromMap(m))
	}
	return &iPs{array: array}
}

func (iR *iPRepository) final() {
}

func NewIPRepository() IPRepository[IP, IPs[IP]] {
	return &iPRepository{}
}
