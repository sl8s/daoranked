package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	oFR := &originFileRepository{}
	oF := oFR.FromMap(map[string]any{
		"id":        "id1",
		"race_id":   "raceId",
		"class_id":  "classId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		oF,
	)
}

func TestOriginFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	oFR := &originFileRepository{}
	osF := oFR.FromMaps([]map[string]any{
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
	})
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{id: "id0", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		osF,
	)
}

func TestOriginFileRepositoryFuncNewOriginFileRepository(t *testing.T) {
	// Success
	nOFR := NewOriginFileRepository()
	assert.Equal(t, &originFileRepository{}, nOFR)
}
