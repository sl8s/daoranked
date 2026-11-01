package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLevelsFuncModels(t *testing.T) {
	// Success
	ls := &levels{
		array: []Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
	}
	assert.Equal(
		t,
		[]Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
		ls.Models(),
	)
}

func TestLevelsFuncSetModels(t *testing.T) {
	// Success
	ls := &levels{
		array: []Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
	}
	ls.SetModels([]Level{
		level{id: "id2", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		level{id: "id3", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
	})
	assert.Equal(
		t,
		[]Level{
			level{id: "id2", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id3", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
		ls.array,
	)
}

func TestLevelsFuncClone(t *testing.T) {
	// Success
	ls := &levels{
		array: []Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
	}
	clonedLs := ls.Clone().(*levels)
	ls.array = append(ls.array, level{id: "id2", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0})
	clonedLs.array[1] = level{id: "id3", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(
		t,
		&levels{
			array: []Level{
				level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
				level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
				level{id: "id2", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			},
		},
		ls,
	)
	assert.Equal(
		t,
		&levels{
			array: []Level{
				level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
				level{id: "id3", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			},
		},
		clonedLs,
	)
}

func TestLevelsFuncToMaps(t *testing.T) {
	// Success
	ls := &levels{
		array: []Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":                 "id0",
				"character_id":       "characterId",
				"created_at":         time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				"level":              1,
				"experience":         0,
				"money":              10,
				"hp":                 200,
				"stamina":            150,
				"strength":           20,
				"strength_modifier":  0,
				"dexterity":          18,
				"dexterity_modifier": 0,
				"willpower":          12,
				"willpower_modifier": 0,
				"magic":              12,
				"magic_modifier":     0,
				"cunning":            20,
				"cunning_modifier":   0,
				"physique":           15,
				"physique_modifier":  0,
			},
			{
				"id":                 "id1",
				"character_id":       "characterId",
				"created_at":         time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				"level":              1,
				"experience":         0,
				"money":              10,
				"hp":                 200,
				"stamina":            150,
				"strength":           20,
				"strength_modifier":  0,
				"dexterity":          18,
				"dexterity_modifier": 0,
				"willpower":          12,
				"willpower_modifier": 0,
				"magic":              12,
				"magic_modifier":     0,
				"cunning":            20,
				"cunning_modifier":   0,
				"physique":           15,
				"physique_modifier":  0,
			},
		},
		ls.ToMaps(),
	)
}

func TestLevelsFuncNewLevels(t *testing.T) {
	// Success
	nLs := NewLevels(
		[]Level{
			level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		},
	)
	assert.Equal(
		t,
		&levels{
			array: []Level{
				level{id: "id0", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
				level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
			},
		},
		nLs,
	)
}
