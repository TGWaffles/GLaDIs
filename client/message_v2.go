package client

import (
	"encoding/json"
	"fmt"

	"github.com/tgwaffles/gladis/discord"
	"github.com/tgwaffles/gladis/discord/message_flags"
)

type sendMessageJSON SendMessageData

func (data SendMessageData) MarshalJSON() ([]byte, error) {
	if data.Flags != nil && message_flags.MessageFlags(*data.Flags).HasFlag(message_flags.IsComponentsV2) {
		if len(data.StickerIds) > 0 {
			return nil, fmt.Errorf("Components V2 messages cannot include stickers")
		}
		if err := discord.VerifyComponentsV2Message(data.Content, data.Embeds, data.Components); err != nil {
			return nil, err
		}
		data.Content = nil
		data.Embeds = nil
	}
	return json.Marshal(sendMessageJSON(data))
}
