package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type VersionRepository[T Version, Y Versions[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type versionRepository struct {
}

func (vR *versionRepository) Dispose() {
}

func (vR *versionRepository) FromMap(m map[string]any) Version {
	return version{
		str: smvgo.GetSafeValue[string](m, "version", ""),
	}
}

func (vR *versionRepository) FromMaps(ms []map[string]any) Versions[Version] {
	array := make([]Version, 0, len(ms))
	for _, m := range ms {
		array = append(array, vR.FromMap(m))
	}
	return &versions{array: array}
}

func (vR *versionRepository) final() {
}

func NewVersionRepository() VersionRepository[Version, Versions[Version]] {
	return &versionRepository{}
}
