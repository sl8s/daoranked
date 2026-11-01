package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type TokenPayload interface {
	smvgo.IModel
	UserId() string
	UserCreatedAt() time.Time
	UserName() string
	UserTypeOAuth() string
	IpIp() string
	Iat() int
	Exp() int
	final()
}

type tokenPayload struct {
	userId        string
	userCreatedAt time.Time
	userName      string
	userTypeOAuth string
	ipIp          string
	iat           int
	exp           int
}

func (tP tokenPayload) Id() string {
	return tP.userId
}

func (tP tokenPayload) UserId() string {
	return tP.userId
}

func (tP tokenPayload) UserCreatedAt() time.Time {
	return tP.userCreatedAt
}

func (tP tokenPayload) UserName() string {
	return tP.userName
}

func (tP tokenPayload) UserTypeOAuth() string {
	return tP.userTypeOAuth
}

func (tP tokenPayload) IpIp() string {
	return tP.ipIp
}

func (tP tokenPayload) Iat() int {
	return tP.iat
}

func (tP tokenPayload) Exp() int {
	return tP.exp
}

func (tP tokenPayload) Clone() smvgo.IModel {
	return tokenPayload{
		userId:        tP.userId,
		userCreatedAt: tP.userCreatedAt,
		userName:      tP.userName,
		userTypeOAuth: tP.userTypeOAuth,
		ipIp:          tP.ipIp,
		iat:           tP.iat,
		exp:           tP.exp,
	}
}

func (tP tokenPayload) ToMap() map[string]any {
	return map[string]any{
		"user_id":         tP.userId,
		"user_created_at": tP.userCreatedAt,
		"user_name":       tP.userName,
		"user_type_oauth": tP.userTypeOAuth,
		"ip_ip":           tP.ipIp,
		"iat":             tP.iat,
		"exp":             tP.exp,
	}
}

func (tP tokenPayload) final() {
}

func NewTokenPayload(
	userId string,
	userCreatedAt time.Time,
	userName string,
	userTypeOAuth string,
	ipIp string,
	iat int,
	exp int) TokenPayload {
	return tokenPayload{
		userId:        userId,
		userCreatedAt: userCreatedAt,
		userName:      userName,
		userTypeOAuth: userTypeOAuth,
		ipIp:          ipIp,
		iat:           iat,
		exp:           exp,
	}
}
