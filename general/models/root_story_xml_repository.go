package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type RootStoryXMLRepository[T RootStoryXML, Y RootStoriesXML[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type rootStoryXMLRepository struct {
}

func (rSXMLR *rootStoryXMLRepository) Dispose() {
}

func (rSXMLR *rootStoryXMLRepository) FromMap(m map[string]any) RootStoryXML {
	mStory := smvgo.GetSafeValue[map[string]any](m, "Story", make(map[string]any, 0))
	mEventList := smvgo.GetSafeValue[map[string]any](mStory, "EventList", make(map[string]any, 0))
	anysE := smvgo.GetSafeValue[[]any](mEventList, "e", make([]any, 0))
	esXML := &esXML{array: make([]EXML, 0)}
	for _, anyE := range anysE {
		mE, existsME := anyE.(map[string]any)
		if !existsME {
			continue
		}
		l := utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(smvgo.GetSafeValue[string](mE, "-L", "-1"), -1)
		if l == -1 {
			continue
		}
		mLevelData := smvgo.GetSafeValue[map[string]any](mE, "LevelData", make(map[string]any, 0))
		if len(mLevelData) <= 0 {
			continue
		}
		mTalentList := smvgo.GetSafeValue[map[string]any](mLevelData, "TalentList", make(map[string]any, 0))
		anysTal := smvgo.GetSafeValue[[]any](mTalentList, "Tal", make([]any, 0))
		tsXML := &talsXML{array: make([]TalXML, 0)}
		for _, anyTal := range anysTal {
			mTal, existsMTal := anyTal.(map[string]any)
			if !existsMTal {
				continue
			}
			tXML := talXML{
				id: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
					smvgo.GetSafeValue[string](mTal, "-ID", "-1"),
					-1,
				),
			}
			smvgo.AddFromIModelsAndNewModel[TalXML](tsXML, tXML)
		}
		mSkillList := smvgo.GetSafeValue[map[string]any](mLevelData, "SkillList", make(map[string]any, 0))
		anysSk := smvgo.GetSafeValue[[]any](mSkillList, "Sk", make([]any, 0))
		ssXML := &sksXML{array: make([]SkXML, 0)}
		for _, anySk := range anysSk {
			mSk, existsMSk := anySk.(map[string]any)
			if !existsMSk {
				continue
			}
			sXML := skXML{
				id: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
					smvgo.GetSafeValue[string](mSk, "-ID", "-1"),
					-1,
				),
			}
			smvgo.AddFromIModelsAndNewModel[SkXML](ssXML, sXML)
		}
		mStatList := smvgo.GetSafeValue[map[string]any](mLevelData, "StatList", make(map[string]any, 0))
		mStrength := smvgo.GetSafeValue[map[string]any](mStatList, "Strength", make(map[string]any, 0))
		mDexterity := smvgo.GetSafeValue[map[string]any](mStatList, "Dexterity", make(map[string]any, 0))
		mWillpower := smvgo.GetSafeValue[map[string]any](mStatList, "Willpower", make(map[string]any, 0))
		mMagic := smvgo.GetSafeValue[map[string]any](mStatList, "Magic", make(map[string]any, 0))
		mCunning := smvgo.GetSafeValue[map[string]any](mStatList, "Cunning", make(map[string]any, 0))
		mConstitution := smvgo.GetSafeValue[map[string]any](mStatList, "Constitution", make(map[string]any, 0))
		mEquippedItems := smvgo.GetSafeValue[map[string]any](mLevelData, "EquippedItems", make(map[string]any, 0))
		anysSlot := smvgo.GetSafeValue[[]any](mEquippedItems, "Slot", make([]any, 0))
		slsXML := &slotsXML{array: make([]SlotXML, 0)}
		for _, anySlot := range anysSlot {
			mSlot, existsMSlot := anySlot.(map[string]any)
			if !existsMSlot {
				continue
			}
			slXML := slotXML{
				index: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
					smvgo.GetSafeValue[string](mSlot, "-Index", "-1"),
					-1,
				),
				resRef: smvgo.GetSafeValue[string](mSlot, "-ResRef", ""),
				stackSize: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
					smvgo.GetSafeValue[string](mSlot, "-StackSize", "-1"),
					-1,
				),
			}
			smvgo.AddFromIModelsAndNewModel[SlotXML](slsXML, slXML)
		}
		lDXML := levelDataXML{
			area: smvgo.GetSafeValue[string](mLevelData, "-Area", ""),
			money: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-Money", "-1"),
				-1,
			),
			currentHealth: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-CurrentHealth", "-1"),
				-1,
			),
			maxHealth: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-MaxHealth", "-1"),
				-1,
			),
			currentStamina: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-CurrentStamina", "-1"),
				-1,
			),
			maxStamina: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-MaxStamina", "-1"),
				-1,
			),
			level: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-Level", "-1"),
				-1,
			),
			xP: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mLevelData, "-XP", "-1"),
				-1,
			),
			talentListXML: talentListXML{talsXML: tsXML},
			skillListXML:  skillListXML{sksXML: ssXML},
			statListXML: statListXML{
				strengthXML: strengthXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mStrength, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mStrength, "-Modifier", "-1"),
						-1,
					),
				},
				dexterityXML: dexterityXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mDexterity, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mDexterity, "-Modifier", "-1"),
						-1,
					),
				},
				willpowerXML: willpowerXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mWillpower, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mWillpower, "-Modifier", "-1"),
						-1,
					),
				},
				magicXML: magicXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mMagic, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mMagic, "-Modifier", "-1"),
						-1,
					),
				},
				cunningXML: cunningXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mCunning, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mCunning, "-Modifier", "-1"),
						-1,
					),
				},
				constitutionXML: constitutionXML{
					base: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mConstitution, "-Base", "-1"),
						-1,
					),
					modifier: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
						smvgo.GetSafeValue[string](mConstitution, "-Modifier", "-1"),
						-1,
					),
				},
			},
			equippedItemsXML: equippedItemsXML{slotsXML: slsXML},
		}
		eXML := eXML{
			id: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mE, "-ID", "-1"),
				-1,
			),
			t: utilities.GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(
				smvgo.GetSafeValue[string](mE, "-t", "-1"),
				-1,
			),
			uTC: utilities.GetDefaultTimeIfNotExistTypeIntFromStr(
				smvgo.GetSafeValue[string](mE, "-utc", "-1"),
			),
			l:            l,
			levelDataXML: lDXML,
		}
		smvgo.AddFromIModelsAndNewModel[EXML](esXML, eXML)
	}
	return rootStoryXML{
		storyXML: storyXML{
			version: utilities.GetDefaultFloatIfNotExistTypeFloatFromStrAndBitSizeAndDefaultFloat(
				smvgo.GetSafeValue[string](mStory, "-Version", "-1.0"),
				32,
				-1.0,
			),
			name:         smvgo.GetSafeValue[string](mStory, "-Name", ""),
			module:       smvgo.GetSafeValue[string](mStory, "-Module", ""),
			eventListXML: eventListXML{esXML: esXML},
		},
	}
}

func (rSXMLR *rootStoryXMLRepository) FromMaps(ms []map[string]any) RootStoriesXML[RootStoryXML] {
	array := make([]RootStoryXML, 0, len(ms))
	for _, m := range ms {
		array = append(array, rSXMLR.FromMap(m))
	}
	return &rootStoriesXML{array: array}
}

func (rSXMLR *rootStoryXMLRepository) final() {
}

func NewRootStoryXMLRepository() RootStoryXMLRepository[RootStoryXML, RootStoriesXML[RootStoryXML]] {
	return &rootStoryXMLRepository{}
}
