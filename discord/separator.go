package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type Separator struct {
	SeparatorType component_type.ComponentType `json:"type"`
	ID            uint32                       `json:"id,omitempty"`
	Divider       *bool                        `json:"divider,omitempty"`
	Spacing       SeparatorSpacing             `json:"spacing,omitempty"`
}

type separatorJSON Separator

func (c Separator) MarshalJSON() ([]byte, error) {
	data := separatorJSON(c)
	data.SeparatorType = component_type.Separator
	return json.Marshal(data)
}

func (c *Separator) Type() component_type.ComponentType { return component_type.Separator }
func (c *Separator) Verify() error                      { return verifyV2Component(c) }

type SeparatorSpacing uint8

const (
	SeparatorSpacingSmall SeparatorSpacing = 1
	SeparatorSpacingLarge SeparatorSpacing = 2
)
