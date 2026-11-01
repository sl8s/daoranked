package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type Character interface {
	smvgo.IModel
	UserId() string
	Iteration() int
	CreatedAt() time.Time
	DeadAt() time.Time
	GenderId() string
	RaceId() string
	ClassId() string
	OriginId() string
	final()
}

type character struct {
	id        string
	userId    string
	iteration int
	createdAt time.Time
	deadAt    time.Time
	genderId  string
	raceId    string
	classId   string
	originId  string
}

func (c character) Id() string {
	return c.id
}

func (c character) UserId() string {
	return c.userId
}

func (c character) Iteration() int {
	return c.iteration
}

func (c character) CreatedAt() time.Time {
	return c.createdAt
}

func (c character) DeadAt() time.Time {
	return c.deadAt
}

func (c character) GenderId() string {
	return c.genderId
}

func (c character) RaceId() string {
	return c.raceId
}

func (c character) ClassId() string {
	return c.classId
}

func (c character) OriginId() string {
	return c.originId
}

func (c character) Clone() smvgo.IModel {
	return character{
		id:        c.id,
		userId:    c.userId,
		iteration: c.iteration,
		createdAt: c.createdAt,
		deadAt:    c.deadAt,
		genderId:  c.genderId,
		raceId:    c.raceId,
		classId:   c.classId,
		originId:  c.originId,
	}
}

func (c character) ToMap() map[string]any {
	return map[string]any{
		"id":         c.id,
		"user_id":    c.userId,
		"iteration":  c.iteration,
		"created_at": c.createdAt,
		"dead_at":    c.deadAt,
		"gender_id":  c.genderId,
		"race_id":    c.raceId,
		"class_id":   c.classId,
		"origin_id":  c.originId,
	}
}

func (c character) final() {
}

func NewCharacter(id string, userId string, iteration int, createdAt time.Time, deadAt time.Time, genderId string, raceId string, classId string, originId string) Character {
	return character{
		id:        id,
		userId:    userId,
		iteration: iteration,
		createdAt: createdAt,
		deadAt:    deadAt,
		genderId:  genderId,
		raceId:    raceId,
		classId:   classId,
		originId:  originId,
	}
}
