package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharacterFileFuncId(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id0", cCF.Id())
}

func TestCompanionCharacterFileFuncName(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", cCF.Name())
}

func TestCompanionCharacterFileFuncGenderId(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "genderId", cCF.GenderId())
}

func TestCompanionCharacterFileFuncRaceId(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "raceId", cCF.RaceId())
}

func TestCompanionCharacterFileFuncClassId(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId", cCF.ClassId())
}

func TestCompanionCharacterFileFuncImageURL(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", cCF.ImageURL())
}

func TestCompanionCharacterFileFuncURL(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", cCF.URL())
}

func TestCompanionCharacterFileFuncClone(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	clonedCCF := cCF.Clone()
	assert.True(t, cCF == clonedCCF)
}

func TestCompanionCharacterFileFuncToMap(t *testing.T) {
	// Success
	cCF := companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id0",
		"name":      "name",
		"gender_id": "genderId",
		"race_id":   "raceId",
		"class_id":  "classId",
		"image_url": "imageURL",
		"url":       "uRL",
	}, cCF.ToMap())
}
