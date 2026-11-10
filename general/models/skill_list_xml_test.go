package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillListXMLFuncId(t *testing.T) {
	// Success
	sLXML := skillListXML{
		sksXML: &sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
	}
	assert.Equal(t, "", sLXML.Id())
}

func TestSkillListXMLFuncSksXML(t *testing.T) {
	// Success
	sLXML := skillListXML{
		sksXML: &sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
	}
	assert.Equal(
		t,
		&sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
		sLXML.SksXML(),
	)
}

func TestSkillListXMLFuncClone(t *testing.T) {
	// Success
	sLXML := skillListXML{
		sksXML: &sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
	}
	clonedSLXML := sLXML.Clone()
	assert.Equal(
		t,
		skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		sLXML,
	)
	assert.Equal(
		t,
		skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		clonedSLXML,
	)
}

func TestSkillListXMLFuncToMap(t *testing.T) {
	// Success
	sLXML := skillListXML{
		sksXML: &sksXML{
			array: []SkXML{
				skXML{id: "0"},
				skXML{id: "1"},
			},
		},
	}
	assert.Equal(t, map[string]any{
		"Sk": []map[string]any{
			{
				"-ID": "0",
			},
			{
				"-ID": "1",
			},
		},
	}, sLXML.ToMap())
}

func TestSkillListXMLFuncNewSkillListXML(t *testing.T) {
	// Success
	nSLXML := NewSkillListXML(&sksXML{
		array: []SkXML{
			skXML{id: "0"},
			skXML{id: "1"},
		},
	},
	)
	assert.Equal(
		t,
		skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		nSLXML,
	)
}
