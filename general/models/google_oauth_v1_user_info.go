package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GoogleOAuthV1UserInfo interface {
	smvgo.IModel
	Email() string
	VerifiedEmail() bool
	Name() string
	GivenName() string
	FamilyName() string
	Picture() string
	final()
}

type googleOAuthV1UserInfo struct {
	id            string
	email         string
	verifiedEmail bool
	name          string
	givenName     string
	familyName    string
	picture       string
}

func (gOAVUI googleOAuthV1UserInfo) Id() string {
	return gOAVUI.id
}

func (gOAVUI googleOAuthV1UserInfo) Email() string {
	return gOAVUI.email
}

func (gOAVUI googleOAuthV1UserInfo) VerifiedEmail() bool {
	return gOAVUI.verifiedEmail
}

func (gOAVUI googleOAuthV1UserInfo) Name() string {
	return gOAVUI.name
}

func (gOAVUI googleOAuthV1UserInfo) GivenName() string {
	return gOAVUI.givenName
}

func (gOAVUI googleOAuthV1UserInfo) FamilyName() string {
	return gOAVUI.familyName
}

func (gOAVUI googleOAuthV1UserInfo) Picture() string {
	return gOAVUI.picture
}

func (gOAVUI googleOAuthV1UserInfo) Clone() smvgo.IModel {
	return googleOAuthV1UserInfo{
		id:            gOAVUI.id,
		email:         gOAVUI.email,
		verifiedEmail: gOAVUI.verifiedEmail,
		name:          gOAVUI.name,
		givenName:     gOAVUI.givenName,
		familyName:    gOAVUI.familyName,
		picture:       gOAVUI.picture,
	}
}

func (gOAVUI googleOAuthV1UserInfo) ToMap() map[string]any {
	return map[string]any{
		"id":             gOAVUI.id,
		"email":          gOAVUI.email,
		"verified_email": gOAVUI.verifiedEmail,
		"name":           gOAVUI.name,
		"given_name":     gOAVUI.givenName,
		"family_name":    gOAVUI.familyName,
		"picture":        gOAVUI.picture,
	}
}

func (gOAVUI googleOAuthV1UserInfo) final() {
}

func NewGoogleOAuthV1UserInfo(id string, email string, verifiedEmail bool, name string, givenName string, familyName string, picture string) GoogleOAuthV1UserInfo {
	return googleOAuthV1UserInfo{
		id:            id,
		email:         email,
		verifiedEmail: verifiedEmail,
		name:          name,
		givenName:     givenName,
		familyName:    familyName,
		picture:       picture,
	}
}
