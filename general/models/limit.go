package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type Limit interface {
	smvgo.IModel
	UserId() string
	UpdatedAt() time.Time
	NumberAttemptsUploadedFiles() int
	final()
}

type limit struct {
	userId                      string
	updatedAt                   time.Time
	numberAttemptsUploadedFiles int
}

func (l limit) Id() string {
	return l.userId
}

func (l limit) UserId() string {
	return l.userId
}

func (l limit) UpdatedAt() time.Time {
	return l.updatedAt
}

func (l limit) NumberAttemptsUploadedFiles() int {
	return l.numberAttemptsUploadedFiles
}

func (l limit) Clone() smvgo.IModel {
	return limit{
		userId:                      l.userId,
		updatedAt:                   l.updatedAt,
		numberAttemptsUploadedFiles: l.numberAttemptsUploadedFiles,
	}
}

func (l limit) ToMap() map[string]any {
	return map[string]any{
		"user_id":                        l.userId,
		"updated_at":                     l.updatedAt,
		"number_attempts_uploaded_files": l.numberAttemptsUploadedFiles,
	}
}

func (l limit) final() {
}

func NewLimit(userId string, updatedAt time.Time, numberAttemptsUploadedFiles int) Limit {
	return limit{
		userId:                      userId,
		updatedAt:                   updatedAt,
		numberAttemptsUploadedFiles: numberAttemptsUploadedFiles,
	}
}
