package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type LevelRepository[T Level, Y Levels[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type levelRepository struct {
}

func (lR *levelRepository) Dispose() {
}

func (lR *levelRepository) FromMap(m map[string]any) Level {
	return level{
		id:                smvgo.GetSafeValue[string](m, "id", ""),
		characterId:       smvgo.GetSafeValue[string](m, "character_id", ""),
		createdAt:         smvgo.GetSafeValue[time.Time](m, "created_at", utilities.GetDefaultTime()),
		level:             smvgo.GetSafeValue[int](m, "level", -1),
		experience:        smvgo.GetSafeValue[int](m, "experience", -1),
		money:             smvgo.GetSafeValue[int](m, "money", -1),
		hP:                smvgo.GetSafeValue[int](m, "hp", -1),
		stamina:           smvgo.GetSafeValue[int](m, "stamina", -1),
		strength:          smvgo.GetSafeValue[int](m, "strength", -1),
		strengthModifier:  smvgo.GetSafeValue[int](m, "strength_modifier", -1),
		dexterity:         smvgo.GetSafeValue[int](m, "dexterity", -1),
		dexterityModifier: smvgo.GetSafeValue[int](m, "dexterity_modifier", -1),
		willpower:         smvgo.GetSafeValue[int](m, "willpower", -1),
		willpowerModifier: smvgo.GetSafeValue[int](m, "willpower_modifier", -1),
		magic:             smvgo.GetSafeValue[int](m, "magic", -1),
		magicModifier:     smvgo.GetSafeValue[int](m, "magic_modifier", -1),
		cunning:           smvgo.GetSafeValue[int](m, "cunning", -1),
		cunningModifier:   smvgo.GetSafeValue[int](m, "cunning_modifier", -1),
		physique:          smvgo.GetSafeValue[int](m, "physique", -1),
		physiqueModifier:  smvgo.GetSafeValue[int](m, "physique_modifier", -1),
	}
}

func (lR *levelRepository) FromMaps(ms []map[string]any) Levels[Level] {
	array := make([]Level, 0, len(ms))
	for _, m := range ms {
		array = append(array, lR.FromMap(m))
	}
	return &levels{array: array}
}

func (lR *levelRepository) final() {
}

func NewLevelRepository() LevelRepository[Level, Levels[Level]] {
	return &levelRepository{}
}
