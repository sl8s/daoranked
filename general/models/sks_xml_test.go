package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSksXMLFuncModels(t *testing.T) {
	// Success
	ssXML := &sksXML{
		array: []SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
	}
	assert.Equal(
		t,
		[]SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
		ssXML.Models(),
	)
}

func TestSksXMLFuncSetModels(t *testing.T) {
	// Success
	ssXML := &sksXML{
		array: []SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
	}
	ssXML.SetModels([]SkXML{
		skXML{id: "2"},
		skXML{id: "3"},
	})
	assert.Equal(
		t,
		[]SkXML{
			skXML{id: "2"},
			skXML{id: "3"},
		},
		ssXML.array,
	)
}

func TestSksXMLFuncClone(t *testing.T) {
	// Success
	ssXML := &sksXML{
		array: []SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
	}
	clonedSsXML := ssXML.Clone().(*sksXML)
	ssXML.array = append(ssXML.array, skXML{id: "2"})
	clonedSsXML.array[1] = skXML{id: "3"}
	assert.Equal(
		t,
		&sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
				skXML{id: "2"},
			},
		},
		ssXML,
	)
	assert.Equal(
		t,
		&sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "3"},
			},
		},
		clonedSsXML,
	)
}

func TestSksXMLFuncToMaps(t *testing.T) {
	// Success
	ssXML := &sksXML{
		array: []SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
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
		ssXML.ToMaps(),
	)
}

func TestSksXMLFuncNewSksXML(t *testing.T) {
	// Success
	nSsXML := NewSksXML(
		[]SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
	)
	assert.Equal(
		t,
		&sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
		nSsXML,
	)
}
