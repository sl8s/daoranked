package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestTokensPayloadsFuncModels(t *testing.T) {
	// Success
	tsPs := &tokensPayloads{
		array: []TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
	}
	assert.Equal(
		t,
		[]TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
		tsPs.Models(),
	)
}

func TestTokensPayloadsFuncSetModels(t *testing.T) {
	// Success
	tsPs := &tokensPayloads{
		array: []TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
	}
	tsPs.SetModels([]TokenPayload{
		tokenPayload{userId: "id2", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		tokenPayload{userId: "id3", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
	})
	assert.Equal(
		t,
		[]TokenPayload{
			tokenPayload{userId: "id2", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id3", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
		tsPs.array,
	)
}

func TestTokensPayloadsFuncClone(t *testing.T) {
	// Success
	tsPs := &tokensPayloads{
		array: []TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
	}
	clonedTsPs := tsPs.Clone().(*tokensPayloads)
	tsPs.array = append(tsPs.array, tokenPayload{userId: "id2", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5})
	clonedTsPs.array[1] = tokenPayload{userId: "id3", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5}
	assert.Equal(
		t,
		&tokensPayloads{
			array: []TokenPayload{
				tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
				tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
				tokenPayload{userId: "id2", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			},
		},
		tsPs,
	)
	assert.Equal(
		t,
		&tokensPayloads{
			array: []TokenPayload{
				tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
				tokenPayload{userId: "id3", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			},
		},
		clonedTsPs,
	)
}

func TestTokensPayloadsFuncToMaps(t *testing.T) {
	// Success
	tsPs := &tokensPayloads{
		array: []TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		tsPs.ToMaps(),
	)
}

func TestTokensPayloadsFuncNewTokensPayloads(t *testing.T) {
	// Success
	tsPs := NewTokensPayloads(
		[]TokenPayload{
			tokenPayload{userId: "id0", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
			tokenPayload{userId: "id1", userCreatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), userName: "userName1", userTypeOAuth: "userTypeOAuth", ipIp: "ipIp", iat: 1, exp: 5},
		},
	)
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
