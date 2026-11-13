package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCharacterEquipmentFileFuncId(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", cEF.Id())
}

func TestCharacterEquipmentFileFuncReferenceId(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", cEF.ReferenceId())
}

func TestCharacterEquipmentFileFuncRequiredStats(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "requiredStats", cEF.RequiredStats())
}

func TestCharacterEquipmentFileFuncName(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", cEF.Name())
}

func TestCharacterEquipmentFileFuncImageURL(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", cEF.ImageURL())
}

func TestCharacterEquipmentFileFuncURL(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", cEF.URL())
}

func TestCharacterEquipmentFileFuncClone(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedCEF := cEF.Clone()
	assert.True(t, cEF == clonedCEF)
}

func TestCharacterEquipmentFileFuncToMap(t *testing.T) {
	// Success
	cEF := characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"reference_id":   "referenceId1",
		"required_stats": "requiredStats",
		"name":           "name",
		"image_url":      "imageURL",
		"url":            "uRL",
	}, cEF.ToMap())
}
