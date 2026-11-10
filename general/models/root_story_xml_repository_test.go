package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestRootStoryXMLRepositoryFuncFromMap(t *testing.T) {
	// Success
	rSXMLR := &rootStoryXMLRepository{}
	rSXML := rSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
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
								"Slot": []any{
									map[string]any{
										"-Index":     "0",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
									map[string]any{
										"-Index":     "1",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
								},
							},
						},
					},
					map[string]any{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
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
								"Slot": []any{
									map[string]any{
										"-Index":     "0",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
									map[string]any{
										"-Index":     "1",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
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
			},
		}},
		rSXML,
	)
	// First condition
	secondRSXMLR := &rootStoryXMLRepository{}
	secondRSXML := secondRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]string{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
						"-L":   "7",
					},
					map[string]string{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
						"-L":   "7",
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
					array: make([]EXML, 0),
				},
			},
		}},
		secondRSXML,
	)
	// Second condition
	thirdRSXMLR := &rootStoryXMLRepository{}
	thirdRSXML := thirdRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
					},
					map[string]any{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
						"-L":   "-1",
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
					array: make([]EXML, 0),
				},
			},
		}},
		thirdRSXML,
	)
	// Third condition
	fourthRSXMLR := &rootStoryXMLRepository{}
	fourthRSXML := fourthRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
						"-L":   "7",
					},
					map[string]any{
						"-ID":       "1",
						"-t":        "2",
						"-utc":      "1257894000",
						"-L":        "7",
						"LevelData": map[string]any{},
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
					array: make([]EXML, 0),
				},
			},
		}},
		fourthRSXML,
	)
	// Fourth condition
	fifthRSXMLR := &rootStoryXMLRepository{}
	fifthRSXML := fifthRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]string{
										"-ID": "0",
									},
									map[string]string{
										"-ID": "1",
									},
								},
							},
						},
					},
					map[string]any{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]string{
										"-ID": "0",
									},
									map[string]string{
										"-ID": "1",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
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
										array: make([]TalXML, 0),
									},
								},
								skillListXML: skillListXML{
									sksXML: &sksXML{
										array: make([]SkXML, 0),
									},
								},
								statListXML: statListXML{
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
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
										array: make([]TalXML, 0),
									},
								},
								skillListXML: skillListXML{
									sksXML: &sksXML{
										array: make([]SkXML, 0),
									},
								},
								statListXML: statListXML{
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
									},
								},
							},
						},
					},
				},
			},
		}},
		fifthRSXML,
	)
	// Fifth condition
	sixthRSXMLR := &rootStoryXMLRepository{}
	sixthRSXML := sixthRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]string{
										"-ID": "0",
									},
									map[string]string{
										"-ID": "1",
									},
								},
							},
						},
					},
					map[string]any{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]string{
										"-ID": "0",
									},
									map[string]string{
										"-ID": "1",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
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
										array: make([]SkXML, 0),
									},
								},
								statListXML: statListXML{
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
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
										array: make([]SkXML, 0),
									},
								},
								statListXML: statListXML{
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
									},
								},
							},
						},
					},
				},
			},
		}},
		sixthRSXML,
	)
	// Sixth condition
	seventhRSXMLR := &rootStoryXMLRepository{}
	seventhRSXML := seventhRSXMLR.FromMap(map[string]any{
		"Story": map[string]any{
			"-Version": "1.1",
			"-Name":    "Name",
			"-Module":  "single player",
			"EventList": map[string]any{
				"e": []any{
					map[string]any{
						"-ID":  "0",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"EquippedItems": map[string]any{
								"Slot": []any{
									map[string]string{
										"-Index":     "0",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
									map[string]string{
										"-Index":     "1",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
								},
							},
						},
					},
					map[string]any{
						"-ID":  "1",
						"-t":   "2",
						"-utc": "1257894000",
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
								"Tal": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"SkillList": map[string]any{
								"Sk": []any{
									map[string]any{
										"-ID": "0",
									},
									map[string]any{
										"-ID": "1",
									},
								},
							},
							"EquippedItems": map[string]any{
								"Slot": []any{
									map[string]string{
										"-Index":     "0",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
									map[string]string{
										"-Index":     "1",
										"-ResRef":    "resRef",
										"-StackSize": "1",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	assert.Equal(t,
		rootStoryXML{storyXML: storyXML{
			version: "1.1",
			name:    "Name",
			module:  "single player",
			eventListXML: eventListXML{
				esXML: &esXML{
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
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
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
									strengthXML:     strengthXML{base: "", modifier: ""},
									dexterityXML:    dexterityXML{base: "", modifier: ""},
									willpowerXML:    willpowerXML{base: "", modifier: ""},
									magicXML:        magicXML{base: "", modifier: ""},
									cunningXML:      cunningXML{base: "", modifier: ""},
									constitutionXML: constitutionXML{base: "", modifier: ""},
								},
								equippedItemsXML: equippedItemsXML{
									slotsXML: &slotsXML{
										array: make([]SlotXML, 0),
									},
								},
							},
						},
					},
				},
			},
		}},
		seventhRSXML,
	)
}

func TestRootStoryXMLRepositoryFuncFromMaps(t *testing.T) {
	// Success
	rSXMLR := &rootStoryXMLRepository{}
	rSsXML := rSXMLR.FromMaps([]map[string]any{
		{
			"Story": map[string]any{
				"-Version": "1.1",
				"-Name":    "Name",
				"-Module":  "single player",
				"EventList": map[string]any{
					"e": []any{
						map[string]any{
							"-ID":  "0",
							"-t":   "2",
							"-utc": "1257894000",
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
									"Tal": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
											"-ID": "1",
										},
									},
								},
								"SkillList": map[string]any{
									"Sk": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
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
									"Slot": []any{
										map[string]any{
											"-Index":     "0",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
										map[string]any{
											"-Index":     "1",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
									},
								},
							},
						},
						map[string]any{
							"-ID":  "1",
							"-t":   "2",
							"-utc": "1257894000",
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
									"Tal": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
											"-ID": "1",
										},
									},
								},
								"SkillList": map[string]any{
									"Sk": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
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
									"Slot": []any{
										map[string]any{
											"-Index":     "0",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
										map[string]any{
											"-Index":     "1",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			"Story": map[string]any{
				"-Version": "1.2",
				"-Name":    "Name",
				"-Module":  "single player",
				"EventList": map[string]any{
					"e": []any{
						map[string]any{
							"-ID":  "0",
							"-t":   "2",
							"-utc": "1257894000",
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
									"Tal": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
											"-ID": "1",
										},
									},
								},
								"SkillList": map[string]any{
									"Sk": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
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
									"Slot": []any{
										map[string]any{
											"-Index":     "0",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
										map[string]any{
											"-Index":     "1",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
									},
								},
							},
						},
						map[string]any{
							"-ID":  "1",
							"-t":   "2",
							"-utc": "1257894000",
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
									"Tal": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
											"-ID": "1",
										},
									},
								},
								"SkillList": map[string]any{
									"Sk": []any{
										map[string]any{
											"-ID": "0",
										},
										map[string]any{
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
									"Slot": []any{
										map[string]any{
											"-Index":     "0",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
										map[string]any{
											"-Index":     "1",
											"-ResRef":    "resRef",
											"-StackSize": "1",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	})
	assert.Equal(
		t,
		&rootStoriesXML{
			array: []RootStoryXML{
				rootStoryXML{storyXML: storyXML{
					version: "1.1",
					name:    "Name",
					module:  "single player",
					eventListXML: eventListXML{
						esXML: &esXML{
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
					},
				}},
				rootStoryXML{storyXML: storyXML{
					version: "1.2",
					name:    "Name",
					module:  "single player",
					eventListXML: eventListXML{
						esXML: &esXML{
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
					},
				}},
			},
		},
		rSsXML,
	)
}

func TestRootStoryXMLRepositoryFuncNewRootStoryXMLRepository(t *testing.T) {
	// Success
	nRSXMLR := NewRootStoryXMLRepository()
	assert.Equal(t, &rootStoryXMLRepository{}, nRSXMLR)
}
