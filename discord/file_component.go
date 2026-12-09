package discord

import (
	"encoding/json"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type File struct {
	FileType component_type.ComponentType `json:"type"`
	ID       uint32                       `json:"id,omitempty"`
	File     UnfurledMediaItem            `json:"file"`
	Spoiler  bool                         `json:"spoiler,omitempty"`
	Name     string                       `json:"name,omitempty"`
	Size     *int                         `json:"size,omitempty"`
}

type fileJSON File

func (c File) MarshalJSON() ([]byte, error) {
	data := fileJSON(c)
	data.FileType = component_type.File
	return json.Marshal(data)
}

func (c *File) Type() component_type.ComponentType { return component_type.File }
func (c *File) Verify() error                      { return verifyV2Component(c) }
