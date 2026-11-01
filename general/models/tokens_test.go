package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTokensFuncModels(t *testing.T) {
	// Success
	ts := &tokens{
		array: []Token{
			token{str: "id0"},
			token{str: "id1"},
		},
	}
	assert.Equal(
		t,
		[]Token{
			token{str: "id0"},
			token{str: "id1"},
		},
		ts.Models(),
	)
}

func TestTokensFuncSetModels(t *testing.T) {
	// Success
	ts := &tokens{
		array: []Token{
			token{str: "id0"},
			token{str: "id1"},
		},
	}
	ts.SetModels([]Token{
		token{str: "id2"},
		token{str: "id3"},
	})
	assert.Equal(
		t,
		[]Token{
			token{str: "id2"},
			token{str: "id3"},
		},
		ts.array,
	)
}

func TestTokensFuncClone(t *testing.T) {
	// Success
	ts := &tokens{
		array: []Token{
			token{str: "id0"},
			token{str: "id1"},
		},
	}
	clonedTs := ts.Clone().(*tokens)
	ts.array = append(ts.array, token{str: "id2"})
	clonedTs.array[1] = token{str: "id3"}
	assert.Equal(
		t,
		&tokens{
			array: []Token{
				token{str: "id0"},
				token{str: "id1"},
				token{str: "id2"},
			},
		},
		ts,
	)
	assert.Equal(
		t,
		&tokens{
			array: []Token{
				token{str: "id0"},
				token{str: "id3"},
			},
		},
		clonedTs,
	)
}

func TestTokensFuncToMaps(t *testing.T) {
	// Success
	ts := &tokens{
		array: []Token{
			token{str: "id0"},
			token{str: "id1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"token": "id0",
			},
			{
				"token": "id1",
			},
		},
		ts.ToMaps(),
	)
}

func TestTokensFuncNewTokens(t *testing.T) {
	// Success
	nTs := NewTokens(
		[]Token{
			token{str: "id0"},
			token{str: "id1"},
		},
	)
	assert.Equal(
		t,
		&tokens{
			array: []Token{
				token{str: "id0"},
				token{str: "id1"},
			},
		},
		nTs,
	)
}
