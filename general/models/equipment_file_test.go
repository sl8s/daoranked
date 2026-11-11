package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentFileFuncId(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", eF.Id())
}

func TestEquipmentFileFuncReferenceId(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", eF.ReferenceId())
}

func TestEquipmentFileFuncRequiredStats(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "requiredStats", eF.RequiredStats())
}

func TestEquipmentFileFuncName(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", eF.Name())
}

func TestEquipmentFileFuncImageURL(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", eF.ImageURL())
}

func TestEquipmentFileFuncURL(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", eF.URL())
}

func TestEquipmentFileFuncClone(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedEF := eF.Clone()
	assert.True(t, eF == clonedEF)
}

func TestEquipmentFileFuncToMap(t *testing.T) {
	// Success
	eF := equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"reference_id":   "referenceId1",
		"required_stats": "requiredStats",
		"name":           "name",
		"image_url":      "imageURL",
		"url":            "uRL",
	}, eF.ToMap())
}

func TestEquipmentFileFuncNewEquipmentFile(t *testing.T) {
	// Success
	nEF := NewEquipmentFile("referenceId1", "requiredStats", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nEF,
	)
}
