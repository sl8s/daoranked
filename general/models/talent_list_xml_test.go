package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentListXMLFuncId(t *testing.T) {
	// Success
	tLXML := talentListXML{
		talsXML: &talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
	}
	assert.Equal(t, "", tLXML.Id())
}

func TestTalentListXMLFuncTalsXML(t *testing.T) {
	// Success
	tLXML := talentListXML{
		talsXML: &talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
	}
	assert.Equal(
		t,
		&talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
		tLXML.TalsXML(),
	)
}

func TestTalentListXMLFuncClone(t *testing.T) {
	// Success
	tLXML := talentListXML{
		talsXML: &talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
	}
	clonedTLXML := tLXML.Clone()
	assert.Equal(
		t,
		talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		tLXML,
	)
	assert.Equal(
		t,
		talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		clonedTLXML,
	)
}

func TestTalentListXMLFuncToMap(t *testing.T) {
	// Success
	tLXML := talentListXML{
		talsXML: &talsXML{
			array: []TalXML{
				talXML{id: "0"},
				talXML{id: "1"},
			},
		},
	}
	assert.Equal(t, map[string]any{
		"Tal": []map[string]any{
			{
				"-ID": "0",
			},
			{
				"-ID": "1",
			},
		},
	}, tLXML.ToMap())
}

func TestTalentListXMLFuncNewTalentListXML(t *testing.T) {
	// Success
	nTLXML := NewTalentListXML(&talsXML{
		array: []TalXML{
			talXML{id: "0"},
			talXML{id: "1"},
		},
	},
	)
	assert.Equal(
		t,
		talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		nTLXML,
	)
}
