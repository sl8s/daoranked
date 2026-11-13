package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharactersFileFuncModels(t *testing.T) {
	// Success
	cCsF := &companionCharactersFile{
		array: []CompanionCharacterFile{
			companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]CompanionCharacterFile{
			companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
		cCsF.Models(),
	)
}

func TestCompanionCharactersFileFuncSetModels(t *testing.T) {
	// Success
	cCsF := &companionCharactersFile{
		array: []CompanionCharacterFile{
			companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	cCsF.SetModels([]CompanionCharacterFile{
		companionCharacterFile{id: "id2", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		companionCharacterFile{id: "id3", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]CompanionCharacterFile{
			companionCharacterFile{id: "id2", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id3", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
		cCsF.array,
	)
}

func TestCompanionCharactersFileFuncClone(t *testing.T) {
	// Success
	cCsF := &companionCharactersFile{
		array: []CompanionCharacterFile{
			companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedCCsF := cCsF.Clone().(*companionCharactersFile)
	cCsF.array = append(cCsF.array, companionCharacterFile{id: "id2", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"})
	clonedCCsF.array[1] = companionCharacterFile{id: "id3", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&companionCharactersFile{
			array: []CompanionCharacterFile{
				companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterFile{id: "id2", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cCsF,
	)
	assert.Equal(
		t,
		&companionCharactersFile{
			array: []CompanionCharacterFile{
				companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterFile{id: "id3", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedCCsF,
	)
}

func TestCompanionCharactersFileFuncToMaps(t *testing.T) {
	// Success
	cCsF := &companionCharactersFile{
		array: []CompanionCharacterFile{
			companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"name":      "name",
				"gender_id": "genderId",
				"race_id":   "raceId",
				"class_id":  "classId",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"name":      "name",
				"gender_id": "genderId",
				"race_id":   "raceId",
				"class_id":  "classId",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		cCsF.ToMaps(),
	)
}
