package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type Level interface {
	smvgo.IModel
	CharacterId() string
	CreatedAt() time.Time
	Level() int
	Experience() int
	Money() int
	HP() int
	Stamina() int
	Strength() int
	StrengthModifier() int
	Dexterity() int
	DexterityModifier() int
	Willpower() int
	WillpowerModifier() int
	Magic() int
	MagicModifier() int
	Cunning() int
	CunningModifier() int
	Physique() int
	PhysiqueModifier() int
	final()
}

type level struct {
	id                string
	characterId       string
	createdAt         time.Time
	level             int
	experience        int
	money             int
	hP                int
	stamina           int
	strength          int
	strengthModifier  int
	dexterity         int
	dexterityModifier int
	willpower         int
	willpowerModifier int
	magic             int
	magicModifier     int
	cunning           int
	cunningModifier   int
	physique          int
	physiqueModifier  int
}

func (l level) Id() string {
	return l.id
}

func (l level) CharacterId() string {
	return l.characterId
}

func (l level) CreatedAt() time.Time {
	return l.createdAt
}

func (l level) Level() int {
	return l.level
}

func (l level) Experience() int {
	return l.experience
}

func (l level) Money() int {
	return l.money
}

func (l level) HP() int {
	return l.hP
}

func (l level) Stamina() int {
	return l.stamina
}

func (l level) Strength() int {
	return l.strength
}

func (l level) StrengthModifier() int {
	return l.strengthModifier
}

func (l level) Dexterity() int {
	return l.dexterity
}

func (l level) DexterityModifier() int {
	return l.dexterityModifier
}

func (l level) Willpower() int {
	return l.willpower
}

func (l level) WillpowerModifier() int {
	return l.willpowerModifier
}

func (l level) Magic() int {
	return l.magic
}

func (l level) MagicModifier() int {
	return l.magicModifier
}

func (l level) Cunning() int {
	return l.cunning
}

func (l level) CunningModifier() int {
	return l.cunningModifier
}

func (l level) Physique() int {
	return l.physique
}

func (l level) PhysiqueModifier() int {
	return l.physiqueModifier
}

func (l level) Clone() smvgo.IModel {
	return level{
		id:                l.id,
		characterId:       l.characterId,
		createdAt:         l.createdAt,
		level:             l.level,
		experience:        l.experience,
		money:             l.money,
		hP:                l.hP,
		stamina:           l.stamina,
		strength:          l.strength,
		strengthModifier:  l.strengthModifier,
		dexterity:         l.dexterity,
		dexterityModifier: l.dexterityModifier,
		willpower:         l.willpower,
		willpowerModifier: l.willpowerModifier,
		magic:             l.magic,
		magicModifier:     l.magicModifier,
		cunning:           l.cunning,
		cunningModifier:   l.cunningModifier,
		physique:          l.physique,
		physiqueModifier:  l.physiqueModifier,
	}
}

func (l level) ToMap() map[string]any {
	return map[string]any{
		"id":                 l.id,
		"character_id":       l.characterId,
		"created_at":         l.createdAt,
		"level":              l.level,
		"experience":         l.experience,
		"money":              l.money,
		"hp":                 l.hP,
		"stamina":            l.stamina,
		"strength":           l.strength,
		"strength_modifier":  l.strengthModifier,
		"dexterity":          l.dexterity,
		"dexterity_modifier": l.dexterityModifier,
		"willpower":          l.willpower,
		"willpower_modifier": l.willpowerModifier,
		"magic":              l.magic,
		"magic_modifier":     l.magicModifier,
		"cunning":            l.cunning,
		"cunning_modifier":   l.cunningModifier,
		"physique":           l.physique,
		"physique_modifier":  l.physiqueModifier,
	}
}

func (l level) final() {
}

func NewLevel(
	id string,
	characterId string,
	createdAt time.Time,
	levelq int,
	experience int,
	money int,
	hP int,
	stamina int,
	strength int,
	strengthModifier int,
	dexterity int,
	dexterityModifier int,
	willpower int,
	willpowerModifier int,
	magic int,
	magicModifier int,
	cunning int,
	cunningModifier int,
	physique int,
	physiqueModifier int) Level {
	return level{
		id:                id,
		characterId:       characterId,
		createdAt:         createdAt,
		level:             levelq,
		experience:        experience,
		money:             money,
		hP:                hP,
		stamina:           stamina,
		strength:          strength,
		strengthModifier:  strengthModifier,
		dexterity:         dexterity,
		dexterityModifier: dexterityModifier,
		willpower:         willpower,
		willpowerModifier: willpowerModifier,
		magic:             magic,
		magicModifier:     magicModifier,
		cunning:           cunning,
		cunningModifier:   cunningModifier,
		physique:          physique,
		physiqueModifier:  physiqueModifier,
	}
}
