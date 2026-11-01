package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type IP interface {
	smvgo.IModel
	UserId() string
	UpdatedAt() time.Time
	Ip() string
	final()
}

type iP struct {
	userId    string
	updatedAt time.Time
	ip        string
}

func (i iP) Id() string {
	return i.userId
}

func (i iP) UserId() string {
	return i.userId
}

func (i iP) UpdatedAt() time.Time {
	return i.updatedAt
}

func (i iP) Ip() string {
	return i.ip
}

func (i iP) Clone() smvgo.IModel {
	return iP{
		userId:    i.userId,
		updatedAt: i.updatedAt,
		ip:        i.ip,
	}
}

func (i iP) ToMap() map[string]any {
	return map[string]any{
		"user_id":    i.userId,
		"updated_at": i.updatedAt,
		"ip":         i.ip,
	}
}

func (i iP) final() {
}

func NewIP(userId string, updatedAt time.Time, ip string) IP {
	return iP{
		userId:    userId,
		updatedAt: updatedAt,
		ip:        ip,
	}
}
