package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type Section struct {
	SectionType component_type.ComponentType `json:"type"`
	ID          uint32                       `json:"id,omitempty"`
	Components  []MessageComponent           `json:"components"`
	Accessory   MessageComponent             `json:"accessory"`
}

type sectionJSON Section

func (c Section) MarshalJSON() ([]byte, error) {
	data := sectionJSON(c)
	data.SectionType = component_type.Section
	return json.Marshal(data)
}

func (c *Section) Type() component_type.ComponentType { return component_type.Section }
func (c *Section) Verify() error                      { return verifyV2Component(c) }

type sectionPayload struct {
	ID         uint32            `json:"id"`
	Components []json.RawMessage `json:"components"`
	Accessory  json.RawMessage   `json:"accessory"`
}

func (c *Section) UnmarshalJSON(data []byte) error {
	var payload sectionPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	components, err := decodeMessageComponents(payload.Components)
	if err != nil {
		return err
	}
	var accessory MessageComponentWrapper
	if len(payload.Accessory) > 0 && string(payload.Accessory) != "null" {
		if err := json.Unmarshal(payload.Accessory, &accessory); err != nil {
			return err
		}
	}
	*c = Section{SectionType: component_type.Section, ID: payload.ID, Components: components, Accessory: accessory.component}
	return nil
}
