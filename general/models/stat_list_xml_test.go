package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestStatListXMLFuncId(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, "", sLXML.Id())
}

func TestStatListXMLFuncStrengthXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, strengthXML{base: "0", modifier: "1"}, sLXML.StrengthXML())
}

func TestStatListXMLFuncDexterityXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, dexterityXML{base: "1", modifier: "2"}, sLXML.DexterityXML())
}

func TestStatListXMLFuncWillpowerXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, willpowerXML{base: "2", modifier: "3"}, sLXML.WillpowerXML())
}

func TestStatListXMLFuncMagicXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, magicXML{base: "3", modifier: "4"}, sLXML.MagicXML())
}

func TestStatListXMLFuncCunningXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, cunningXML{base: "4", modifier: "5"}, sLXML.CunningXML())
}

func TestStatListXMLFuncConstitutionXML(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, constitutionXML{base: "5", modifier: "6"}, sLXML.ConstitutionXML())
}

func TestStatListXMLFuncClone(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	clonedSLXML := sLXML.Clone()
	assert.Equal(
		t,
		statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		sLXML,
	)
	assert.Equal(
		t,
		statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		clonedSLXML,
	)
}

func TestStatListXMLFuncToMap(t *testing.T) {
	// Success
	sLXML := statListXML{
		strengthXML:     strengthXML{base: "0", modifier: "1"},
		dexterityXML:    dexterityXML{base: "1", modifier: "2"},
		willpowerXML:    willpowerXML{base: "2", modifier: "3"},
		magicXML:        magicXML{base: "3", modifier: "4"},
		cunningXML:      cunningXML{base: "4", modifier: "5"},
		constitutionXML: constitutionXML{base: "5", modifier: "6"},
	}
	assert.Equal(t, map[string]any{
		"Strength": map[string]any{
			"-Base":     "0",
			"-Modifier": "1",
		},
		"Dexterity": map[string]any{
			"-Base":     "1",
			"-Modifier": "2",
		},
		"Willpower": map[string]any{
			"-Base":     "2",
			"-Modifier": "3",
		},
		"Magic": map[string]any{
			"-Base":     "3",
			"-Modifier": "4",
		},
		"Cunning": map[string]any{
			"-Base":     "4",
			"-Modifier": "5",
		},
		"Constitution": map[string]any{
			"-Base":     "5",
			"-Modifier": "6",
		},
	}, sLXML.ToMap())
}

func TestStatListXMLFuncNewStatListXML(t *testing.T) {
	// Success
	nSLXML := NewStatListXML(
		strengthXML{base: "0", modifier: "1"},
		dexterityXML{base: "1", modifier: "2"},
		willpowerXML{base: "2", modifier: "3"},
		magicXML{base: "3", modifier: "4"},
		cunningXML{base: "4", modifier: "5"},
		constitutionXML{base: "5", modifier: "6"},
	)
	assert.Equal(
		t,
		statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		nSLXML,
	)
}
