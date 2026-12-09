package discord

import (
	"encoding/json"
	"fmt"

	"github.com/tgwaffles/gladis/discord/component_type"
	"github.com/tgwaffles/gladis/discord/text_input_style"
)

type ModalSubmitData struct {
	CustomId   string             `json:"custom_id"`
	Components []MessageComponent `json:"components"`
}

type modalSubmitPayload struct {
	CustomId   *string           `json:"custom_id"`
	Components []json.RawMessage `json:"components"`
}

func (m *ModalSubmitData) UnmarshalJSON(data []byte) error {
	var payload modalSubmitPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	if payload.CustomId == nil {
		return fmt.Errorf("custom_id is missing or not a string")
	}
	if payload.Components == nil {
		return fmt.Errorf("components is missing or not an array")
	}
	components, err := decodeMessageComponents(payload.Components)
	if err != nil {
		return err
	}
	*m = ModalSubmitData{CustomId: *payload.CustomId, Components: components}
	return nil
}

type TextInput struct {
	TextInputType component_type.ComponentType    `json:"type"`
	CustomId      string                          `json:"custom_id"`
	Style         text_input_style.TextInputStyle `json:"style"`
	Label         string                          `json:"label"`
	MinLength     *int                            `json:"min_length,omitempty"`
	MaxLength     *int                            `json:"max_length,omitempty"`
	Required      bool                            `json:"required"`
	Value         *string                         `json:"value,omitempty"`
	Placeholder   string                          `json:"placeholder"`
}

func (t TextInput) MarshalJSON() ([]byte, error) {
	type Alias TextInput

	var inner Alias
	inner = Alias(t)
	inner.TextInputType = component_type.TextInput

	return json.Marshal(inner)
}

func (t *TextInput) Type() component_type.ComponentType {
	return component_type.TextInput
}

func (t *TextInput) Verify() error {
	if t.CustomId == "" {
		return ErrComponentMustHaveCustomId{t}
	}
	if len(t.CustomId) > 100 {
		return ErrInvalidPropertyLength{
			Component:      t,
			PropertyName:   "custom_id",
			MaxLength:      100,
			MinLength:      1,
			PropertyLength: len(t.CustomId),
			PropertyValue:  t.CustomId,
		}
	}
	if t.Style == 0 {
		return ErrComponentMustHaveStyle{t}
	}

	if t.Label == "" {
		return ErrComponentMissingProperty{t, "label"}
	}
	if len(t.Label) > 45 {
		return ErrInvalidPropertyLength{
			Component:      t,
			PropertyName:   "label",
			MaxLength:      45,
			MinLength:      1,
			PropertyLength: len(t.Label),
			PropertyValue:  t.Label,
		}
	}

	// if len(t.Value) > 4000 {
	// 	return ErrInvalidPropertyLength{
	// 		Component:      t,
	// 		PropertyName:   "value",
	// 		MaxLength:      4000,
	// 		MinLength:      1,
	// 		PropertyLength: len(t.Value),
	// 		PropertyValue:  t.Value,
	// 	}
	// }

	if len(t.Placeholder) > 100 {
		return ErrInvalidPropertyLength{
			Component:      t,
			PropertyName:   "placeholder",
			MaxLength:      100,
			MinLength:      1,
			PropertyLength: len(t.Placeholder),
			PropertyValue:  t.Placeholder,
		}
	}

	return nil
}
