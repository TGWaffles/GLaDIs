package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type MediaGallery struct {
	MediaGalleryType component_type.ComponentType `json:"type"`
	ID               uint32                       `json:"id,omitempty"`
	Items            []MediaGalleryItem           `json:"items"`
}

type mediaGalleryJSON MediaGallery

func (c MediaGallery) MarshalJSON() ([]byte, error) {
	data := mediaGalleryJSON(c)
	data.MediaGalleryType = component_type.MediaGallery
	return json.Marshal(data)
}

func (c *MediaGallery) Type() component_type.ComponentType { return component_type.MediaGallery }
func (c *MediaGallery) Verify() error                      { return verifyV2Component(c) }

type MediaGalleryItem struct {
	Media       UnfurledMediaItem `json:"media"`
	Description *string           `json:"description,omitempty"`
	Spoiler     bool              `json:"spoiler,omitempty"`
}
