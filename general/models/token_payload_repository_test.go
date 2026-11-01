package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestTokenPayloadRepositoryFuncFromMap(t *testing.T) {
	// Success
	tPR := &tokenPayloadRepository{}
	tP := tPR.FromMap(map[string]any{
		"user_id":         "id0",
		"user_created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"user_name":       "userName1",
		"user_type_oauth": "userTypeOAuth",
		"ip_ip":           "ipIp",
		"iat":             1,
		"exp":             5,
	})
	assert.Equal(t,
		tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		tP,
	)
}

func TestTokenPayloadRepositoryFuncFromMaps(t *testing.T) {
	// Success
	tPR := &tokenPayloadRepository{}
	tsPs := tPR.FromMaps([]map[string]any{
		{
			"user_id":         "id0",
			"user_created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"user_name":       "userName1",
			"user_type_oauth": "userTypeOAuth",
			"ip_ip":           "ipIp",
			"iat":             1,
			"exp":             5,
		},
		{
			"user_id":         "id1",
			"user_created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"user_name":       "userName1",
			"user_type_oauth": "userTypeOAuth",
			"ip_ip":           "ipIp",
			"iat":             1,
			"exp":             5,
		},
	})
	assert.Equal(
		t,
		&tokensPayloads{
			array: []TokenPayload{
				tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
				tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			},
		},
		tsPs,
	)
}

func TestTokenPayloadRepositoryFuncNewTokenPayloadRepository(t *testing.T) {
	// Success
	nTPR := NewTokenPayloadRepository()
	assert.Equal(t, &tokenPayloadRepository{}, nTPR)
}
