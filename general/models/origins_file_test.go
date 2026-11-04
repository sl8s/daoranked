package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginsFileFuncModels(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]OriginFile{
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		osF.Models(),
	)
}

func TestOriginsFileFuncSetModels(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	osF.SetModels([]OriginFile{
		originFile{originId: "originId2", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		originFile{originId: "originId3", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]OriginFile{
			originFile{originId: "originId2", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId3", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		osF.array,
	)
}

func TestOriginsFileFuncClone(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedOsF := osF.Clone().(*originsFile)
	osF.array = append(osF.array, originFile{originId: "originId2", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedOsF.array[1] = originFile{originId: "originId3", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{originId: "originId2", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		osF,
	)
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{originId: "originId3", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedOsF,
	)
}

func TestOriginsFileFuncToMaps(t *testing.T) {
	// Success
	osF := &originsFile{
		array: []OriginFile{
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"origin_id": "originId0",
				"race_id":   "raceId2",
				"class_id":  "classId3",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"origin_id": "originId1",
				"race_id":   "raceId2",
				"class_id":  "classId3",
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
			originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nOsF,
	)
}
