package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExceptionalTalentsFileFuncModels(t *testing.T) {
	// Success
	eTsF := &exceptionalTalentsFile{
		array: []ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		eTsF.Models(),
	)
}

func TestExceptionalTalentsFileFuncSetModels(t *testing.T) {
	// Success
	eTsF := &exceptionalTalentsFile{
		array: []ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	eTsF.SetModels([]ExceptionalTalentFile{
		exceptionalTalentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		exceptionalTalentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]ExceptionalTalentFile{
			exceptionalTalentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		eTsF.array,
	)
}

func TestExceptionalTalentsFileFuncClone(t *testing.T) {
	// Success
	eTsF := &exceptionalTalentsFile{
		array: []ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedETsF := eTsF.Clone().(*exceptionalTalentsFile)
	eTsF.array = append(eTsF.array, exceptionalTalentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedETsF.array[1] = exceptionalTalentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&exceptionalTalentsFile{
			array: []ExceptionalTalentFile{
				exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
				exceptionalTalentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		eTsF,
	)
	assert.Equal(
		t,
		&exceptionalTalentsFile{
			array: []ExceptionalTalentFile{
				exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				exceptionalTalentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedETsF,
	)
}

func TestExceptionalTalentsFileFuncToMaps(t *testing.T) {
	// Success
	eTsF := &exceptionalTalentsFile{
		array: []ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		eTsF.ToMaps(),
	)
}

func TestExceptionalTalentsFileFuncNewExceptionalTalentsFile(t *testing.T) {
	// Success
	nETsF := NewExceptionalTalentsFile(
		[]ExceptionalTalentFile{
			exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&exceptionalTalentsFile{
			array: []ExceptionalTalentFile{
				exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nETsF,
	)
}
