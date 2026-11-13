package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationEquipmentFileFuncId(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", sEF.Id())
}

func TestSpecializationEquipmentFileFuncReferenceId(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", sEF.ReferenceId())
}

func TestSpecializationEquipmentFileFuncSpecializationId(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "specializationId", sEF.SpecializationId())
}

func TestSpecializationEquipmentFileFuncRequiredStats(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "requiredStats", sEF.RequiredStats())
}

func TestSpecializationEquipmentFileFuncName(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", sEF.Name())
}

func TestSpecializationEquipmentFileFuncImageURL(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", sEF.ImageURL())
}

func TestSpecializationEquipmentFileFuncURL(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", sEF.URL())
}

func TestSpecializationEquipmentFileFuncClone(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedSEF := sEF.Clone()
	assert.True(t, sEF == clonedSEF)
}

func TestSpecializationEquipmentFileFuncToMap(t *testing.T) {
	// Success
	sEF := specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"reference_id":      "referenceId1",
		"specialization_id": "specializationId",
		"required_stats":    "requiredStats",
		"name":              "name",
		"image_url":         "imageURL",
		"url":               "uRL",
	}, sEF.ToMap())
}
