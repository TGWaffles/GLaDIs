package discord

import (
	"encoding/json"
	"fmt"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type MessageComponentWrapper struct {
	component MessageComponent
}

type componentHeader struct {
	Type component_type.ComponentType `json:"type"`
}

func (m MessageComponentWrapper) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.component)
}

func (m *MessageComponentWrapper) UnmarshalJSON(data []byte) error {
	var header componentHeader
	if err := json.Unmarshal(data, &header); err != nil {
		return fmt.Errorf("decode component type: %w", err)
	}
	var component MessageComponent
	switch header.Type {
	case component_type.ActionRow:
		component = &ActionRow{}
	case component_type.Button:
		component = &Button{}
	case component_type.StringSelect, component_type.UserSelect, component_type.RoleSelect, component_type.MentionableSelect, component_type.ChannelSelect:
		component = &SelectMenu{}
	case component_type.TextInput:
		component = &TextInput{}
	case component_type.Section:
		component = &Section{}
	case component_type.TextDisplay:
		component = &TextDisplay{}
	case component_type.Thumbnail:
		component = &Thumbnail{}
	case component_type.MediaGallery:
		component = &MediaGallery{}
	case component_type.File:
		component = &File{}
	case component_type.Separator:
		component = &Separator{}
	case component_type.Container:
		component = &Container{}
	case 0:
		return fmt.Errorf("component type is required")
	default:
		m.component = &UnknownComponent{componentType: header.Type, raw: append(json.RawMessage(nil), data...)}
		return nil
	}
	if err := json.Unmarshal(data, component); err != nil {
		return fmt.Errorf("decode component %d: %w", header.Type, err)
	}
	m.component = component
	return nil
}

// UnknownComponent lets a message decode even when Discord adds a component
// type we don't support yet. It preserves that component's JSON
// so callers can still read the rest of the message without losing its contents.
type UnknownComponent struct {
	componentType component_type.ComponentType
	raw           json.RawMessage
}

func (c *UnknownComponent) Type() component_type.ComponentType { return c.componentType }
func (c *UnknownComponent) MarshalJSON() ([]byte, error)       { return json.Marshal(c.raw) }
func (c *UnknownComponent) Verify() error {
	return fmt.Errorf("unsupported component type %d", c.componentType)
}

func decodeMessageComponents(raw []json.RawMessage) ([]MessageComponent, error) {
	components := make([]MessageComponent, 0, len(raw))
	for i, data := range raw {
		var wrapper MessageComponentWrapper
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return nil, fmt.Errorf("component %d: %w", i, err)
		}
		components = append(components, wrapper.component)
	}
	return components, nil
}

type MessageComponent interface {
	Type() component_type.ComponentType
	Verify() error
}

type ActionRow struct {
	RowType    component_type.ComponentType `json:"type"`
	Components []MessageComponent           `json:"components"`
}

type actionRowPayload struct {
	Components []json.RawMessage `json:"components"`
}

func (a ActionRow) MarshalJSON() ([]byte, error) {
	type Alias ActionRow

	var inner Alias
	inner = Alias(a)
	inner.RowType = component_type.ActionRow

	return json.Marshal(inner)
}

func (a *ActionRow) UnmarshalJSON(data []byte) error {
	var row actionRowPayload
	if err := json.Unmarshal(data, &row); err != nil {
		return err
	}
	components, err := decodeMessageComponents(row.Components)
	if err != nil {
		return err
	}
	*a = ActionRow{RowType: component_type.ActionRow, Components: components}
	return nil
}

func (a *ActionRow) Type() component_type.ComponentType {
	return component_type.ActionRow
}

func (a *ActionRow) Verify() error {
	if len(a.Components) > 5 {
		return ErrTooManyComponents{a.Components}
	}
	for _, component := range a.Components {
		// Check the component is NOT another action row
		if component.Type() == component_type.ActionRow {
			return ErrNestedActionRow{a.Components}
		}

		err := component.Verify()
		if err != nil {
			return err
		}
	}
	return nil
}

type MessageComponentData struct {
	CustomId string                       `json:"custom_id"`
	Type     component_type.ComponentType `json:"component_type"`
	Values   []string                     `json:"values"`
	Resolved *ResolvedData                `json:"resolved,omitempty"`
}
