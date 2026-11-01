package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGendersXRacesFileFuncModels(t *testing.T) {
	// Success
	gsXRsF := &gendersXRacesFile{
		array: []GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		gsXRsF.Models(),
	)
}

func TestGendersXRacesFileFuncSetModels(t *testing.T) {
	// Success
	gsXRsF := &gendersXRacesFile{
		array: []GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	gsXRsF.SetModels([]GenderXRaceFile{
		genderXRaceFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		genderXRaceFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]GenderXRaceFile{
			genderXRaceFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		gsXRsF.array,
	)
}

func TestGendersXRacesFileFuncClone(t *testing.T) {
	// Success
	gsXRsF := &gendersXRacesFile{
		array: []GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedGsXRsF := gsXRsF.Clone().(*gendersXRacesFile)
	gsXRsF.array = append(gsXRsF.array, genderXRaceFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedGsXRsF.array[1] = genderXRaceFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&gendersXRacesFile{
			array: []GenderXRaceFile{
				genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
				genderXRaceFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		gsXRsF,
	)
	assert.Equal(
		t,
		&gendersXRacesFile{
			array: []GenderXRaceFile{
				genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				genderXRaceFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedGsXRsF,
	)
}

func TestGendersXRacesFileFuncToMaps(t *testing.T) {
	// Success
	gsXRsF := &gendersXRacesFile{
		array: []GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
		gsXRsF.ToMaps(),
	)
}

func TestGendersXRacesFileFuncNewGendersXRacesFile(t *testing.T) {
	// Success
	nGsXRsF := NewGendersXRacesFile(
		[]GenderXRaceFile{
			genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&gendersXRacesFile{
			array: []GenderXRaceFile{
				genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nGsXRsF,
	)
}
