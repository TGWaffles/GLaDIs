package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type TextDisplay struct {
	TextDisplayType component_type.ComponentType `json:"type"`
	ID              uint32                       `json:"id,omitempty"`
	Content         string                       `json:"content"`
}

type textDisplayJSON TextDisplay

func (c TextDisplay) MarshalJSON() ([]byte, error) {
	data := textDisplayJSON(c)
	data.TextDisplayType = component_type.TextDisplay
	return json.Marshal(data)
}

func (c *TextDisplay) Type() component_type.ComponentType { return component_type.TextDisplay }
func (c *TextDisplay) Verify() error                      { return verifyV2Component(c) }
