package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type Thumbnail struct {
	ThumbnailType component_type.ComponentType `json:"type"`
	ID            uint32                       `json:"id,omitempty"`
	Media         UnfurledMediaItem            `json:"media"`
	Description   *string                      `json:"description,omitempty"`
	Spoiler       bool                         `json:"spoiler,omitempty"`
}

type thumbnailJSON Thumbnail

func (c Thumbnail) MarshalJSON() ([]byte, error) {
	data := thumbnailJSON(c)
	data.ThumbnailType = component_type.Thumbnail
	return json.Marshal(data)
}

func (c *Thumbnail) Type() component_type.ComponentType { return component_type.Thumbnail }
func (c *Thumbnail) Verify() error                      { return verifyV2Component(c) }
