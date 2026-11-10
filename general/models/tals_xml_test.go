package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalsXMLFuncModels(t *testing.T) {
	// Success
	tsXML := &talsXML{
		array: []TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	}
	assert.Equal(
		t,
		[]TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
		tsXML.Models(),
	)
}

func TestTalsXMLFuncSetModels(t *testing.T) {
	// Success
	tsXML := &talsXML{
		array: []TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	}
	tsXML.SetModels([]TalXML{
		talXML{id: "2"},
		talXML{id: "3"},
	})
	assert.Equal(
		t,
		[]TalXML{
			talXML{id: "2"},
			talXML{id: "3"},
		},
		tsXML.array,
	)
}

func TestTalsXMLFuncClone(t *testing.T) {
	// Success
	tsXML := &talsXML{
		array: []TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	}
	clonedTsXML := tsXML.Clone().(*talsXML)
	tsXML.array = append(tsXML.array, talXML{id: "2"})
	clonedTsXML.array[1] = talXML{id: "3"}
	assert.Equal(
		t,
		&talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
				talXML{id: "2"},
			},
		},
		tsXML,
	)
	assert.Equal(
		t,
		&talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "3"},
			},
		},
		clonedTsXML,
	)
}

func TestTalsXMLFuncToMaps(t *testing.T) {
	// Success
	tsXML := &talsXML{
		array: []TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"-ID": "0",
			},
			{
				"-ID": "1",
			},
		},
		tsXML.ToMaps(),
	)
}

func TestTalsXMLFuncNewTalsXML(t *testing.T) {
	// Success
	nTsXML := NewTalsXML(
		[]TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	)
	assert.Equal(
		t,
		&talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
		nTsXML,
	)
}
