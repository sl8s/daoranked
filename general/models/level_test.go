package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLevelFuncId(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, "id1", l.Id())
}

func TestLevelFuncCharacterId(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, "characterId", l.CharacterId())
}

func TestLevelFuncCreatedAt(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), l.CreatedAt())
}

func TestLevelFuncLevelq(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 1, l.Level())
}

func TestLevelFuncExperience(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.Experience())
}

func TestLevelFuncMoney(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 10, l.Money())
}

func TestLevelFuncHP(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 200, l.HP())
}

func TestLevelFuncStamina(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 150, l.Stamina())
}

func TestLevelFuncStrength(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 20, l.Strength())
}

func TestLevelFuncStrengthModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.StrengthModifier())
}

func TestLevelFuncDexterity(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 18, l.Dexterity())
}

func TestLevelFuncDexterityModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.DexterityModifier())
}

func TestLevelFuncWillpower(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 12, l.Willpower())
}

func TestLevelFuncWillpowerModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.WillpowerModifier())
}

func TestLevelFuncMagic(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 12, l.Magic())
}

func TestLevelFuncMagicModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.MagicModifier())
}

func TestLevelFuncCunning(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 20, l.Cunning())
}

func TestLevelFuncCunningModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.CunningModifier())
}

func TestLevelFuncPhysique(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 15, l.Physique())
}

func TestLevelFuncPhysiqueModifier(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, 0, l.PhysiqueModifier())
}

func TestLevelFuncClone(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	clonedL := l.Clone()
	assert.True(t, l == clonedL)
}

func TestLevelFuncToMap(t *testing.T) {
	// Success
	l := level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0}
	assert.Equal(t, map[string]any{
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
	}, l.ToMap())
}

func TestLevelFuncNewLevel(t *testing.T) {
	// Success
	nL := NewLevel("id1", "characterId", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), 1, 0, 10, 200, 150, 20, 0, 18, 0, 12, 0, 12, 0, 20, 0, 15, 0).(level)
	assert.Equal(
		t,
		level{id: "id1", characterId: "characterId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), level: 1, experience: 0, money: 10, hP: 200, stamina: 150, strength: 20, strengthModifier: 0, dexterity: 18, dexterityModifier: 0, willpower: 12, willpowerModifier: 0, magic: 12, magicModifier: 0, cunning: 20, cunningModifier: 0, physique: 15, physiqueModifier: 0},
		nL,
	)
}
