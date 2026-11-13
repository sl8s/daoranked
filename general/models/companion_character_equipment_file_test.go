package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharacterEquipmentFileFuncId(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", cCEF.Id())
}

func TestCompanionCharacterEquipmentFileFuncReferenceId(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "referenceId1", cCEF.ReferenceId())
}

func TestCompanionCharacterEquipmentFileFuncCompanionCharacterId(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "companionCharacterId", cCEF.CompanionCharacterId())
}

func TestCompanionCharacterEquipmentFileFuncRequiredStats(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "requiredStats", cCEF.RequiredStats())
}

func TestCompanionCharacterEquipmentFileFuncName(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", cCEF.Name())
}

func TestCompanionCharacterEquipmentFileFuncImageURL(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", cCEF.ImageURL())
}

func TestCompanionCharacterEquipmentFileFuncURL(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", cCEF.URL())
}

func TestCompanionCharacterEquipmentFileFuncClone(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedCCEF := cCEF.Clone()
	assert.True(t, cCEF == clonedCCEF)
}

func TestCompanionCharacterEquipmentFileFuncToMap(t *testing.T) {
	// Success
	cCEF := companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"reference_id":           "referenceId1",
		"companion_character_id": "companionCharacterId",
		"required_stats":         "requiredStats",
		"name":                   "name",
		"image_url":              "imageURL",
		"url":                    "uRL",
	}, cCEF.ToMap())
}
