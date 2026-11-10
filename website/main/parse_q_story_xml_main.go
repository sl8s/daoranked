package main

import (
	"log"
	"website/services"
)

// Success: 0
func main() {
	errorITSFPQSXMLM := services.InitToServiceForParseQStoryXMLMain()
	if errorITSFPQSXMLM != nil {
		log.Printf("Error: %v", errorITSFPQSXMLM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		return
	}
	xml, errorRX := instance.ReadXML("main", "./assets/q_Story.xml")
	if errorRX != nil {
		log.Printf("Error: %v", errorRX)
		return
	}
	// Story
	mStory := xml["Story"].(map[string]any)
	log.Printf("Story[Version, Name, Module]: %s, %s, %s", mStory["-Version"], mStory["-Name"], mStory["-Module"])
	// EventList
	mEventList := mStory["EventList"].(map[string]any)
	anysE := mEventList["e"].([]any)
	for _, anyE := range anysE {
		// e
		mE := anyE.(map[string]any)
		l, existsL := mE["-L"]
		if !existsL {
			continue
		}
		log.Printf("e[ID, T, utc, L]: %s, %s, %s, %s", mE["-ID"], mE["-t"], mE["-utc"], l)
		mLevelData, existsMLevelData := mE["LevelData"].(map[string]any)
		if !existsMLevelData {
			continue
		}
		// LevelData
		log.Printf("LevelData[Area, Money, CurrentHealth, MaxHealth, CurrentStamina, MaxStamina, Level, XP]: %s, %s, %s, %s, %s, %s, %s, %s",
			mLevelData["-Area"],
			mLevelData["-Money"],
			mLevelData["-CurrentHealth"],
			mLevelData["-MaxHealth"],
			mLevelData["-CurrentStamina"],
			mLevelData["-MaxStamina"],
			mLevelData["-Level"],
			mLevelData["-XP"])
		// TalentList
		mTalentList := mLevelData["TalentList"].(map[string]any)
		anysTal := mTalentList["Tal"].([]any)
		for _, anyTal := range anysTal {
			// Tal
			mTal := anyTal.(map[string]any)
			log.Printf("Tal[ID]: %s", mTal["-ID"])
		}
		// SkillList
		mSkillList := mLevelData["SkillList"].(map[string]any)
		anysSk := mSkillList["Sk"].([]any)
		for _, anySk := range anysSk {
			// Sk
			mSk := anySk.(map[string]any)
			log.Printf("Sk[ID]: %s", mSk["-ID"])
		}
		// StatList
		mStatList := mLevelData["StatList"].(map[string]any)
		mStrength := mStatList["Strength"].(map[string]any)
		log.Printf("Strength[Base, Modifier]: %s, %s", mStrength["-Base"], mStrength["-Modifier"])
		mDexterity := mStatList["Dexterity"].(map[string]any)
		log.Printf("Dexterity[Base, Modifier]: %s, %s", mDexterity["-Base"], mDexterity["-Modifier"])
		mWillpower := mStatList["Willpower"].(map[string]any)
		log.Printf("Willpower[Base, Modifier]: %s, %s", mWillpower["-Base"], mWillpower["-Modifier"])
		mMagic := mStatList["Magic"].(map[string]any)
		log.Printf("Magic[Base, Modifier]: %s, %s", mMagic["-Base"], mMagic["-Modifier"])
		mCunning := mStatList["Cunning"].(map[string]any)
		log.Printf("Cunning[Base, Modifier]: %s, %s", mCunning["-Base"], mCunning["-Modifier"])
		mConstitution := mStatList["Constitution"].(map[string]any)
		log.Printf("Constitution[Base, Modifier]: %s, %s", mConstitution["-Base"], mConstitution["-Modifier"])
		// EquippedItems
		mEquippedItems := mLevelData["EquippedItems"].(map[string]any)
		anysSlot := mEquippedItems["Slot"].([]any)
		for _, anySlot := range anysSlot {
			// Slot
			mSlot := anySlot.(map[string]any)
			log.Printf("Slot[Index, ResRef, StackSize]: %s, %s, %s", mSlot["-Index"], mSlot["-ResRef"], mSlot["-StackSize"])
		}
	}
}
