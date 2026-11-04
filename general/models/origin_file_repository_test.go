package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	oFR := &originFileRepository{}
	oF := oFR.FromMap(map[string]any{
		"origin_id": "originId1",
		"race_id":   "raceId",
		"class_id":  "classId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		originFile{originId: "originId1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		oF,
	)
}

func TestOriginFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	oFR := &originFileRepository{}
	osF := oFR.FromMaps([]map[string]any{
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
	})
	assert.Equal(
		t,
		&originsFile{
			array: []OriginFile{
				originFile{originId: "originId0", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
				originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
