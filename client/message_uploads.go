package client

import "github.com/tgwaffles/gladis/discord"

func (data *SendMessageData) GetMessageAttachments() []discord.MessageAttachment { return data.Files }
func (data *SendMessageData) SetDiscordAttachments(attachments []discord.Attachment) {
	data.Attachments = attachments
}
