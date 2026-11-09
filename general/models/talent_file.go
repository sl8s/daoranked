package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalentFile interface {
	smvgo.IModel
	TalentId() string
	ClassId() string
	SkillId() string
	RequiredLevel() int
	RequiredStats() string
	Parent() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type talentFile struct {
	talentId      string
	classId       string
	skillId       string
	requiredLevel int
	requiredStats string
	parent        string
	name          string
	imageURL      string
	uRL           string
}

func (tF talentFile) Id() string {
	return fmt.Sprintf("%s_%s", tF.talentId, tF.classId)
}

func (tF talentFile) TalentId() string {
	return tF.talentId
}

func (tF talentFile) ClassId() string {
	return tF.classId
}

func (tF talentFile) SkillId() string {
	return tF.skillId
}

func (tF talentFile) RequiredLevel() int {
	return tF.requiredLevel
}

func (tF talentFile) RequiredStats() string {
	return tF.requiredStats
}

func (tF talentFile) Parent() string {
	return tF.parent
}

func (tF talentFile) Name() string {
	return tF.name
}

func (tF talentFile) ImageURL() string {
	return tF.imageURL
}

func (tF talentFile) URL() string {
	return tF.uRL
}

func (tF talentFile) Clone() smvgo.IModel {
	return talentFile{
		talentId:      tF.talentId,
		classId:       tF.classId,
		skillId:       tF.skillId,
		requiredLevel: tF.requiredLevel,
		requiredStats: tF.requiredStats,
		parent:        tF.parent,
		name:          tF.name,
		imageURL:      tF.imageURL,
		uRL:           tF.uRL,
	}
}

func (tF talentFile) ToMap() map[string]any {
	return map[string]any{
		"talent_id":      tF.talentId,
		"class_id":       tF.classId,
		"skill_id":       tF.skillId,
		"required_level": tF.requiredLevel,
		"required_stats": tF.requiredStats,
		"parent":         tF.parent,
		"name":           tF.name,
		"image_url":      tF.imageURL,
		"url":            tF.uRL,
	}
}

func (tF talentFile) final() {
}

func NewTalentFile(talentId string, classId string, skillId string, requiredLevel int, requiredStats string, parent string, name string, imageURL string, uRL string) TalentFile {
	return talentFile{
		talentId:      talentId,
		classId:       classId,
		skillId:       skillId,
		requiredLevel: requiredLevel,
		requiredStats: requiredStats,
		parent:        parent,
		name:          name,
		imageURL:      imageURL,
		uRL:           uRL,
	}
}
