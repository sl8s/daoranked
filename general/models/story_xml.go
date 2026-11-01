package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type StoryXML interface {
	smvgo.IModel
	Version() float64
	Name() string
	Module() string
	EventListXML() EventListXML
	final()
}

type storyXML struct {
	version      float64
	name         string
	module       string
	eventListXML EventListXML
}

func (sXML storyXML) Id() string {
	return fmt.Sprintf("%f", sXML.version)
}

func (sXML storyXML) Version() float64 {
	return sXML.version
}

func (sXML storyXML) Name() string {
	return sXML.name
}

func (sXML storyXML) Module() string {
	return sXML.module
}

func (sXML storyXML) EventListXML() EventListXML {
	return sXML.eventListXML
}

func (sXML storyXML) Clone() smvgo.IModel {
	return storyXML{
		version:      sXML.version,
		name:         sXML.name,
		module:       sXML.module,
		eventListXML: sXML.eventListXML.Clone().(EventListXML),
	}
}

func (sXML storyXML) ToMap() map[string]any {
	return map[string]any{
		"-Version":  sXML.version,
		"-Name":     sXML.name,
		"-Module":   sXML.module,
		"EventList": sXML.eventListXML.ToMap(),
	}
}

func (sXML storyXML) final() {
}

func NewStoryXML(version float64, name string, module string, eventListXML EventListXML) StoryXML {
	return storyXML{
		version:      version,
		name:         name,
		module:       module,
		eventListXML: eventListXML,
	}
}
