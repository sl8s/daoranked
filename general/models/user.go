package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type User interface {
	smvgo.IModel
	CreatedAt() time.Time
	Name() string
	TypeOAuth() string
	final()
}

type user struct {
	id        string
	createdAt time.Time
	name      string
	typeOAuth string
}

func (u user) Id() string {
	return u.id
}

func (u user) CreatedAt() time.Time {
	return u.createdAt
}

func (u user) Name() string {
	return u.name
}

func (u user) TypeOAuth() string {
	return u.typeOAuth
}

func (u user) Clone() smvgo.IModel {
	return user{
		id:        u.id,
		createdAt: u.createdAt,
		name:      u.name,
		typeOAuth: u.typeOAuth,
	}
}

func (u user) ToMap() map[string]any {
	return map[string]any{
		"id":         u.id,
		"created_at": u.createdAt,
		"name":       u.name,
		"type_oauth": u.typeOAuth,
	}
}

func (u user) final() {
}

func NewUser(id string, createdAt time.Time, name string, typeOAuth string) User {
	return user{
		id:        id,
		createdAt: createdAt,
		name:      name,
		typeOAuth: typeOAuth,
	}
}
