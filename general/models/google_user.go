package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type GoogleUser interface {
	smvgo.IModel
	UserId() string
	CreatedAt() time.Time
	Email() string
	final()
}

type googleUser struct {
	id        string
	userId    string
	createdAt time.Time
	email     string
}

func (gU googleUser) Id() string {
	return gU.id
}

func (gU googleUser) UserId() string {
	return gU.userId
}

func (gU googleUser) CreatedAt() time.Time {
	return gU.createdAt
}

func (gU googleUser) Email() string {
	return gU.email
}

func (gU googleUser) Clone() smvgo.IModel {
	return googleUser{
		id:        gU.id,
		userId:    gU.userId,
		createdAt: gU.createdAt,
		email:     gU.email,
	}
}

func (gU googleUser) ToMap() map[string]any {
	return map[string]any{
		"id":         gU.id,
		"user_id":    gU.userId,
		"created_at": gU.createdAt,
		"email":      gU.email,
	}
}

func (gU googleUser) final() {
}

func NewGoogleUser(id string, userId string, createdAt time.Time, email string) GoogleUser {
	return googleUser{
		id:        id,
		userId:    userId,
		createdAt: createdAt,
		email:     email,
	}
}
