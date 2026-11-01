package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationsFileFuncModels(t *testing.T) {
	// Success
	ssF := &specializationsFile{
		array: []SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssF.Models(),
	)
}

func TestSpecializationsFileFuncSetModels(t *testing.T) {
	// Success
	ssF := &specializationsFile{
		array: []SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	ssF.SetModels([]SpecializationFile{
		specializationFile{id: "id2", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		specializationFile{id: "id3", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]SpecializationFile{
			specializationFile{id: "id2", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id3", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssF.array,
	)
}

func TestSpecializationsFileFuncClone(t *testing.T) {
	// Success
	ssF := &specializationsFile{
		array: []SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedSsF := ssF.Clone().(*specializationsFile)
	ssF.array = append(ssF.array, specializationFile{id: "id2", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedSsF.array[1] = specializationFile{id: "id3", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&specializationsFile{
			array: []SpecializationFile{
				specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationFile{id: "id2", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssF,
	)
	assert.Equal(
		t,
		&specializationsFile{
			array: []SpecializationFile{
				specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationFile{id: "id3", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedSsF,
	)
}

func TestSpecializationsFileFuncToMaps(t *testing.T) {
	// Success
	ssF := &specializationsFile{
		array: []SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"class_id":  "classId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"class_id":  "classId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		ssF.ToMaps(),
	)
}

func TestSpecializationsFileFuncNewSpecializationsFile(t *testing.T) {
	// Success
	nSsF := NewSpecializationsFile(
		[]SpecializationFile{
			specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&specializationsFile{
			array: []SpecializationFile{
				specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nSsF,
	)
}
