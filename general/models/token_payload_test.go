package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestTokenPayloadFuncId(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, "id1", tP.Id())
}

func TestTokenPayloadFuncUserId(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, "id1", tP.UserId())
}

func TestTokenPayloadFuncUserCreatedAt(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), tP.UserCreatedAt())
}

func TestTokenPayloadFuncUserName(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, "userName1", tP.UserName())
}

func TestTokenPayloadFuncUserTypeOAuth(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, "userTypeOAuth", tP.UserTypeOAuth())
}

func TestTokenPayloadFuncIpIp(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, "ipIp", tP.IpIp())
}

func TestTokenPayloadFuncIat(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, 1, tP.Iat())
}

func TestTokenPayloadFuncExp(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, 5, tP.Exp())
}

func TestTokenPayloadFuncClone(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	clonedTP := tP.Clone()
	assert.True(t, tP == clonedTP)
}

func TestTokenPayloadFuncToMap(t *testing.T) {
	// Success
	tP := tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(t, map[string]any{
		"user_id":         "id1",
		"user_created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"user_name":       "userName1",
		"user_type_oauth": "userTypeOAuth",
		"ip_ip":           "ipIp",
		"iat":             1,
		"exp":             5,
	}, tP.ToMap())
}

func TestTokenPayloadFuncNewTokenPayload(t *testing.T) {
	// Success
	tP := NewTokenPayload("id1", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), "userName1", "userTypeOAuth", "ipIp", 1, 5).(tokenPayload)
	assert.Equal(
		t,
		tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		tP,
	)
}
