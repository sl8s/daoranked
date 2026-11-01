package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginsFileFuncModels(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		osF.Models(),
	)
}

func TestOriginsFileFuncSetModels(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	osF.SetModels([]OriginFile{
		originFile{id: "id2", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		originFile{id: "id3", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]OriginFile{
			originFile{id: "id2", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id3", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		osF.array,
	)
}

func TestOriginsFileFuncClone(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedOsF := osF.Clone().(*originsFile)
	osF.array = append(osF.array, originFile{id: "id2", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedOsF.array[1] = originFile{id: "id3", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{id: "id2", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		osF,
	)
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{id: "id3", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedOsF,
	)
}

func TestOriginsFileFuncToMaps(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"race_id":   "raceId",
				"class_id":  "classId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"race_id":   "raceId",
				"class_id":  "classId",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		osF.ToMaps(),
	)
}

func TestOriginsFileFuncNewOriginsFile(t *testing.T) {
	// Success
	nOsF := NewOriginsFile(
		[]OriginFile{
			originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nOsF,
	)
}
