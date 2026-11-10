package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestEsXMLFuncModels(t *testing.T) {
	// Success
	esqXML := &esXML{
		array: []EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
	}
	assert.Equal(
		t,
		[]EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
		esqXML.Models(),
	)
}

func TestEsXMLFuncSetModels(t *testing.T) {
	// Success
	esqXML := &esXML{
		array: []EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
	}
	esqXML.SetModels([]EXML{
		eXML{
			id:  "2",
			t:   "2",
			uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			l:   "7",
			levelDataXML: levelDataXML{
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
		},
		eXML{
			id:  "3",
			t:   "2",
			uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			l:   "7",
			levelDataXML: levelDataXML{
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
		},
	})
	assert.Equal(
		t,
		[]EXML{
			eXML{
				id:  "2",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "3",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
		esqXML.array,
	)
}

func TestEsXMLFuncClone(t *testing.T) {
	// Success
	esqXML := &esXML{
		array: []EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
	}
	clonedEsXML := esqXML.Clone().(*esXML)
	esqXML.array = append(esqXML.array, eXML{
		id:  "2",
		t:   "2",
		uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		l:   "7",
		levelDataXML: levelDataXML{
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
	})
	clonedEsXML.array[1] = eXML{
		id:  "3",
		t:   "2",
		uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		l:   "7",
		levelDataXML: levelDataXML{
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
	}
	assert.Equal(
		t,
		&esXML{
			array: []EXML{
				eXML{
					id:  "0",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
				eXML{
					id:  "1",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
				eXML{
					id:  "2",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
			},
		},
		esqXML,
	)
	assert.Equal(
		t,
		&esXML{
			array: []EXML{
				eXML{
					id:  "0",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
				eXML{
					id:  "3",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
			},
		},
		clonedEsXML,
	)
}

func TestEsXMLFuncToMaps(t *testing.T) {
	// Success
	esqXML := &esXML{
		array: []EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"-ID":  "0",
				"-t":   "2",
				"-utc": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				"-L":   "7",
				"LevelData": map[string]any{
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
				},
			},
			{
				"-ID":  "1",
				"-t":   "2",
				"-utc": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				"-L":   "7",
				"LevelData": map[string]any{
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
				},
			},
		},
		esqXML.ToMaps(),
	)
}

func TestEsXMLFuncNewEsXML(t *testing.T) {
	// Success
	nEsXML := NewEsXML(
		[]EXML{
			eXML{
				id:  "0",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
			eXML{
				id:  "1",
				t:   "2",
				uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
				l:   "7",
				levelDataXML: levelDataXML{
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
			},
		},
	)
	assert.Equal(
		t,
		&esXML{
			array: []EXML{
				eXML{
					id:  "0",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
				eXML{
					id:  "1",
					t:   "2",
					uTC: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
					l:   "7",
					levelDataXML: levelDataXML{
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
				},
			},
		},
		nEsXML,
	)
}
