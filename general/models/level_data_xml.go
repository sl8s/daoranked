package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type LevelDataXML interface {
	smvgo.IModel
	Area() string
	Money() int
	CurrentHealth() int
	MaxHealth() int
	CurrentStamina() int
	MaxStamina() int
	Level() int
	XP() int
	TalentListXML() TalentListXML
	SkillListXML() SkillListXML
	StatListXML() StatListXML
	EquippedItemsXML() EquippedItemsXML
	final()
}

type levelDataXML struct {
	area             string
	money            int
	currentHealth    int
	maxHealth        int
	currentStamina   int
	maxStamina       int
	level            int
	xP               int
	talentListXML    TalentListXML
	skillListXML     SkillListXML
	statListXML      StatListXML
	equippedItemsXML EquippedItemsXML
}

func (lDXML levelDataXML) Id() string {
	return lDXML.area
}

func (lDXML levelDataXML) Area() string {
	return lDXML.area
}

func (lDXML levelDataXML) Money() int {
	return lDXML.money
}

func (lDXML levelDataXML) CurrentHealth() int {
	return lDXML.currentHealth
}

func (lDXML levelDataXML) MaxHealth() int {
	return lDXML.maxHealth
}

func (lDXML levelDataXML) CurrentStamina() int {
	return lDXML.currentStamina
}

func (lDXML levelDataXML) MaxStamina() int {
	return lDXML.maxStamina
}

func (lDXML levelDataXML) Level() int {
	return lDXML.level
}

func (lDXML levelDataXML) XP() int {
	return lDXML.xP
}

func (lDXML levelDataXML) TalentListXML() TalentListXML {
	return lDXML.talentListXML
}

func (lDXML levelDataXML) SkillListXML() SkillListXML {
	return lDXML.skillListXML
}

func (lDXML levelDataXML) StatListXML() StatListXML {
	return lDXML.statListXML
}

func (lDXML levelDataXML) EquippedItemsXML() EquippedItemsXML {
	return lDXML.equippedItemsXML
}

func (lDXML levelDataXML) Clone() smvgo.IModel {
	return levelDataXML{
		area:             lDXML.area,
		money:            lDXML.money,
		currentHealth:    lDXML.currentHealth,
		maxHealth:        lDXML.maxHealth,
		currentStamina:   lDXML.currentStamina,
		maxStamina:       lDXML.maxStamina,
		level:            lDXML.level,
		xP:               lDXML.xP,
		talentListXML:    lDXML.talentListXML.Clone().(TalentListXML),
		skillListXML:     lDXML.skillListXML.Clone().(SkillListXML),
		statListXML:      lDXML.statListXML.Clone().(StatListXML),
		equippedItemsXML: lDXML.equippedItemsXML.Clone().(EquippedItemsXML),
	}
}

func (lDXML levelDataXML) ToMap() map[string]any {
	return map[string]any{
		"-Area":           lDXML.area,
		"-Money":          lDXML.money,
		"-CurrentHealth":  lDXML.currentHealth,
		"-MaxHealth":      lDXML.maxHealth,
		"-CurrentStamina": lDXML.currentStamina,
		"-MaxStamina":     lDXML.maxStamina,
		"-Level":          lDXML.level,
		"-XP":             lDXML.xP,
		"TalentList":      lDXML.talentListXML.ToMap(),
		"SkillList":       lDXML.skillListXML.ToMap(),
		"StatList":        lDXML.statListXML.ToMap(),
		"EquippedItems":   lDXML.equippedItemsXML.ToMap(),
	}
}

func (lDXML levelDataXML) final() {
}

func NewLevelDataXML(
	area string,
	money int,
	currentHealth int,
	maxHealth int,
	currentStamina int,
	maxStamina int,
	level int,
	xP int,
	talentListXML TalentListXML,
	skillListXML SkillListXML,
	statListXML StatListXML,
	equippedItemsXML EquippedItemsXML) LevelDataXML {
	return levelDataXML{
		area:             area,
		money:            money,
		currentHealth:    currentHealth,
		maxHealth:        maxHealth,
		currentStamina:   currentStamina,
		maxStamina:       maxStamina,
		level:            level,
		xP:               xP,
		talentListXML:    talentListXML,
		skillListXML:     skillListXML,
		statListXML:      statListXML,
		equippedItemsXML: equippedItemsXML,
	}
}
