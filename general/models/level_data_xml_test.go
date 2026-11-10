package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLevelDataXMLFuncId(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "Ostagar1", lDXML.Id())
}

func TestLevelDataXMLFuncArea(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "Ostagar1", lDXML.Area())
}

func TestLevelDataXMLFuncMoney(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "11000", lDXML.Money())
}

func TestLevelDataXMLFuncCurrentHealth(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "110", lDXML.CurrentHealth())
}

func TestLevelDataXMLFuncMaxHealth(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "120", lDXML.MaxHealth())
}

func TestLevelDataXMLFuncCurrentStamina(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "110", lDXML.CurrentStamina())
}

func TestLevelDataXMLFuncMaxStamina(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "120", lDXML.MaxStamina())
}

func TestLevelDataXMLFuncLevel(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "7", lDXML.Level())
}

func TestLevelDataXMLFuncXP(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, "1200", lDXML.XP())
}

func TestLevelDataXMLFuncTalentListXML(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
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
		lDXML.TalentListXML(),
	)
}

func TestLevelDataXMLFuncSkillListXML(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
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
		lDXML.SkillListXML(),
	)
}

func TestLevelDataXMLFuncStatListXML(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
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
		lDXML.StatListXML(),
	)
}

func TestLevelDataXMLFuncEquippedItemsXML(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(
		t,
		equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
		lDXML.EquippedItemsXML(),
	)
}

func TestLevelDataXMLFuncClone(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	clonedLDXML := lDXML.Clone()
	assert.Equal(
		t,
		levelDataXML{
			area:           "Ostagar1",
			money:          "11000",
			currentHealth:  "110",
			maxHealth:      "120",
			currentStamina: "110",
			maxStamina:     "120",
			level:          "7",
			xP:             "1200",
			talentListXML: talentListXML{
				talsXML: &talsXML{
					array: []TalXML{
						talXML{id: "0"},
						talXML{id: "1"},
					},
				},
			},
			skillListXML: skillListXML{
				sksXML: &sksXML{
					array: []SkXML{
						skXML{id: "0"},
						skXML{id: "1"},
					},
				},
			},
			statListXML: statListXML{
				strengthXML:     strengthXML{base: "0", modifier: "1"},
				dexterityXML:    dexterityXML{base: "1", modifier: "2"},
				willpowerXML:    willpowerXML{base: "2", modifier: "3"},
				magicXML:        magicXML{base: "3", modifier: "4"},
				cunningXML:      cunningXML{base: "4", modifier: "5"},
				constitutionXML: constitutionXML{base: "5", modifier: "6"},
			},
			equippedItemsXML: equippedItemsXML{
				slotsXML: &slotsXML{
					array: []SlotXML{
						slotXML{index: "0", resRef: "resRef", stackSize: "1"},
						slotXML{index: "1", resRef: "resRef", stackSize: "1"},
					},
				},
			},
		},
		lDXML,
	)
	assert.Equal(
		t,
		levelDataXML{
			area:           "Ostagar1",
			money:          "11000",
			currentHealth:  "110",
			maxHealth:      "120",
			currentStamina: "110",
			maxStamina:     "120",
			level:          "7",
			xP:             "1200",
			talentListXML: talentListXML{
				talsXML: &talsXML{
					array: []TalXML{
						talXML{id: "0"},
						talXML{id: "1"},
					},
				},
			},
			skillListXML: skillListXML{
				sksXML: &sksXML{
					array: []SkXML{
						skXML{id: "0"},
						skXML{id: "1"},
					},
				},
			},
			statListXML: statListXML{
				strengthXML:     strengthXML{base: "0", modifier: "1"},
				dexterityXML:    dexterityXML{base: "1", modifier: "2"},
				willpowerXML:    willpowerXML{base: "2", modifier: "3"},
				magicXML:        magicXML{base: "3", modifier: "4"},
				cunningXML:      cunningXML{base: "4", modifier: "5"},
				constitutionXML: constitutionXML{base: "5", modifier: "6"},
			},
			equippedItemsXML: equippedItemsXML{
				slotsXML: &slotsXML{
					array: []SlotXML{
						slotXML{index: "0", resRef: "resRef", stackSize: "1"},
						slotXML{index: "1", resRef: "resRef", stackSize: "1"},
					},
				},
			},
		},
		clonedLDXML,
	)
}

func TestLevelDataXMLFuncToMap(t *testing.T) {
	// Success
	lDXML := levelDataXML{
		area:           "Ostagar1",
		money:          "11000",
		currentHealth:  "110",
		maxHealth:      "120",
		currentStamina: "110",
		maxStamina:     "120",
		level:          "7",
		xP:             "1200",
		talentListXML: talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML: skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML: statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML: equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	}
	assert.Equal(t, map[string]any{
		"-Area":           "Ostagar1",
		"-Money":          "11000",
		"-CurrentHealth":  "110",
		"-MaxHealth":      "120",
		"-CurrentStamina": "110",
		"-MaxStamina":     "120",
		"-Level":          "7",
		"-XP":             "1200",
		"TalentList": map[string]any{
			"Tal": []map[string]any{
				{
					"-ID": "0",
				},
				{
					"-ID": "1",
				},
			},
		},
		"SkillList": map[string]any{
			"Sk": []map[string]any{
				{
					"-ID": "0",
				},
				{
					"-ID": "1",
				},
			},
		},
		"StatList": map[string]any{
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
		},
		"EquippedItems": map[string]any{
			"Slot": []map[string]any{
				{
					"-Index":     "0",
					"-ResRef":    "resRef",
					"-StackSize": "1",
				},
				{
					"-Index":     "1",
					"-ResRef":    "resRef",
					"-StackSize": "1",
				},
			},
		},
	}, lDXML.ToMap())
}

func TestLevelDataXMLFuncNewLevelDataXML(t *testing.T) {
	// Success
	nLDXML := NewLevelDataXML(
		"Ostagar1",
		"11000",
		"110",
		"120",
		"110",
		"120",
		"7",
		"1200",
		talentListXML{
			talsXML: &talsXML{
				array: []TalXML{
					talXML{id: "0"},
					talXML{id: "1"},
				},
			},
		},
		skillListXML{
			sksXML: &sksXML{
				array: []SkXML{
					skXML{id: "0"},
					skXML{id: "1"},
				},
			},
		},
		statListXML{
			strengthXML:     strengthXML{base: "0", modifier: "1"},
			dexterityXML:    dexterityXML{base: "1", modifier: "2"},
			willpowerXML:    willpowerXML{base: "2", modifier: "3"},
			magicXML:        magicXML{base: "3", modifier: "4"},
			cunningXML:      cunningXML{base: "4", modifier: "5"},
			constitutionXML: constitutionXML{base: "5", modifier: "6"},
		},
		equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
	)
	assert.Equal(
		t,
		levelDataXML{
			area:           "Ostagar1",
			money:          "11000",
			currentHealth:  "110",
			maxHealth:      "120",
			currentStamina: "110",
			maxStamina:     "120",
			level:          "7",
			xP:             "1200",
			talentListXML: talentListXML{
				talsXML: &talsXML{
					array: []TalXML{
						talXML{id: "0"},
						talXML{id: "1"},
					},
				},
			},
			skillListXML: skillListXML{
				sksXML: &sksXML{
					array: []SkXML{
						skXML{id: "0"},
						skXML{id: "1"},
					},
				},
			},
			statListXML: statListXML{
				strengthXML:     strengthXML{base: "0", modifier: "1"},
				dexterityXML:    dexterityXML{base: "1", modifier: "2"},
				willpowerXML:    willpowerXML{base: "2", modifier: "3"},
				magicXML:        magicXML{base: "3", modifier: "4"},
				cunningXML:      cunningXML{base: "4", modifier: "5"},
				constitutionXML: constitutionXML{base: "5", modifier: "6"},
			},
			equippedItemsXML: equippedItemsXML{
				slotsXML: &slotsXML{
					array: []SlotXML{
						slotXML{index: "0", resRef: "resRef", stackSize: "1"},
						slotXML{index: "1", resRef: "resRef", stackSize: "1"},
					},
				},
			},
		},
		nLDXML,
	)
}
