package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type RootStoryXML interface {
	smvgo.IModel
	StoryXML() StoryXML
	final()
}

type rootStoryXML struct {
	storyXML StoryXML
}

func (rSXML rootStoryXML) Id() string {
	return rSXML.storyXML.Id()
}

func (rSXML rootStoryXML) StoryXML() StoryXML {
	return rSXML.storyXML
}

func (rSXML rootStoryXML) Clone() smvgo.IModel {
	return rootStoryXML{
		storyXML: rSXML.storyXML.Clone().(StoryXML),
	}
}

func (rSXML rootStoryXML) ToMap() map[string]any {
	return map[string]any{
		"Story": rSXML.storyXML.ToMap(),
	}
}

func (rSXML rootStoryXML) final() {
}

func NewRootStoryXML(storyXML StoryXML) RootStoryXML {
	return rootStoryXML{
		storyXML: storyXML,
	}
}
