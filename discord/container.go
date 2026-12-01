package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type Container struct {
	ContainerType component_type.ComponentType `json:"type"`
	ID            uint32                       `json:"id,omitempty"`
	Components    []MessageComponent           `json:"components"`
	AccentColor   *int                         `json:"accent_color,omitempty"`
	Spoiler       bool                         `json:"spoiler,omitempty"`
}

type containerJSON Container

func (c Container) MarshalJSON() ([]byte, error) {
	data := containerJSON(c)
	data.ContainerType = component_type.Container
	return json.Marshal(data)
}

func (c *Container) Type() component_type.ComponentType { return component_type.Container }
func (c *Container) Verify() error                      { return verifyV2Component(c) }

type containerPayload struct {
	ID          uint32            `json:"id"`
	Components  []json.RawMessage `json:"components"`
	AccentColor *int              `json:"accent_color"`
	Spoiler     bool              `json:"spoiler"`
}

func (c *Container) UnmarshalJSON(data []byte) error {
	var payload containerPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	components, err := decodeMessageComponents(payload.Components)
	if err != nil {
		return err
	}
	*c = Container{ContainerType: component_type.Container, ID: payload.ID, Components: components, AccentColor: payload.AccentColor, Spoiler: payload.Spoiler}
	return nil
}
