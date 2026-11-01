package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassesFileFuncModels(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		csF.Models(),
	)
}

func TestClassesFileFuncSetModels(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	csF.SetModels([]ClassFile{
		classFile{id: "id2", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		classFile{id: "id3", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]ClassFile{
			classFile{id: "id2", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id3", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		csF.array,
	)
}

func TestClassesFileFuncClone(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedCsF := csF.Clone().(*classesFile)
	csF.array = append(csF.array, classFile{id: "id2", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedCsF.array[1] = classFile{id: "id3", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{id: "id2", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		csF,
	)
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{id: "id3", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedCsF,
	)
}

func TestClassesFileFuncToMaps(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"race_id":   "raceId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"race_id":   "raceId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		csF.ToMaps(),
	)
}

func TestClassesFileFuncNewClassesFile(t *testing.T) {
	// Success
	nCsF := NewClassesFile(
		[]ClassFile{
			classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nCsF,
	)
}
