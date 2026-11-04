package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassesFileFuncModels(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]ClassFile{
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		csF.Models(),
	)
}

func TestClassesFileFuncSetModels(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	csF.SetModels([]ClassFile{
		classFile{classId: "classId2", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		classFile{classId: "classId3", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]ClassFile{
			classFile{classId: "classId2", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId3", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		csF.array,
	)
}

func TestClassesFileFuncClone(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedCsF := csF.Clone().(*classesFile)
	csF.array = append(csF.array, classFile{classId: "classId2", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedCsF.array[1] = classFile{classId: "classId3", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{classId: "classId2", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		csF,
	)
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{classId: "classId3", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedCsF,
	)
}

func TestClassesFileFuncToMaps(t *testing.T) {
	// Success
	csF := &classesFile{
		array: []ClassFile{
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"class_id":  "classId0",
				"race_id":   "raceId2",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"class_id":  "classId1",
				"race_id":   "raceId2",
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
			classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nCsF,
	)
}
