package discord

import (
	"encoding/json"
	"fmt"

	"github.com/tgwaffles/gladis/discord/interaction_callback_type"
	"github.com/tgwaffles/gladis/discord/message_flags"
)

type messageCallbackJSON MessageCallbackData
type responseEditJSON ResponseEditData
type webhookRequestJSON WebhookRequest
type interactionResponseJSON InteractionResponse

type retainedMessageCallbackPayload struct {
	messageCallbackJSON
	Attachments []Attachment `json:"attachments"`
}

type v2ResponseEditPayload struct {
	responseEditJSON
	Content         json.RawMessage     `json:"content"`
	Embeds          []Embed             `json:"embeds"`
	Components      *[]MessageComponent `json:"components,omitempty"`
	Attachments     *[]Attachment       `json:"attachments,omitempty"`
	AllowedMentions *AllowedMentions    `json:"allowed_mentions,omitempty"`
}

func isComponentsV2(flags *int) bool {
	return flags != nil && message_flags.MessageFlags(*flags).HasFlag(message_flags.IsComponentsV2)
}

func (data MessageCallbackData) MarshalJSON() ([]byte, error) {
	if data.RetainedAttachments != nil {
		attachments, err := prepareAttachments(data.Attachments, data.RetainedAttachments)
		if err != nil {
			return nil, err
		}
		data.DiscordAttachments = attachments
	}
	if isComponentsV2(data.Flags) {
		if err := VerifyComponentsV2Message(data.Content, data.Embeds, data.Components); err != nil {
			return nil, err
		}
		data.Content = nil
		data.Embeds = nil
	}
	if data.RetainedAttachments != nil {
		return json.Marshal(retainedMessageCallbackPayload{messageCallbackJSON: messageCallbackJSON(data), Attachments: data.DiscordAttachments})
	}
	return json.Marshal(messageCallbackJSON(data))
}

func (data ResponseEditData) MarshalJSON() ([]byte, error) {
	if data.RetainedAttachments != nil {
		attachments, err := prepareAttachments(data.Attachments, data.RetainedAttachments)
		if err != nil {
			return nil, err
		}
		data.DiscordAttachments = attachments
	}
	if !isComponentsV2(data.Flags) {
		return json.Marshal(responseEditJSON(data))
	}
	if err := VerifyComponentsV2Message(data.Content, data.Embeds, data.Components); err != nil {
		return nil, err
	}
	payload := v2ResponseEditPayload{
		responseEditJSON: responseEditJSON(data),
		// Discord keeps existing content and embeds unless they are explicitly cleared during conversion.
		Content: json.RawMessage("null"), Embeds: []Embed{}, AllowedMentions: data.AllowedMentions,
	}
	if data.Components != nil {
		payload.Components = &data.Components
	}
	if data.DiscordAttachments != nil {
		payload.Attachments = &data.DiscordAttachments
	}
	return json.Marshal(payload)
}

func (data WebhookRequest) MarshalJSON() ([]byte, error) {
	if isComponentsV2(data.Flags) {
		if err := VerifyComponentsV2Message(data.Content, data.Embeds, data.Components); err != nil {
			return nil, err
		}
		data.Content = nil
		data.Embeds = nil
	}
	return json.Marshal(webhookRequestJSON(data))
}

func (response InteractionResponse) MarshalJSON() ([]byte, error) {
	data := interactionResponseJSON(response)
	var callback *MessageCallbackData
	var flags *int
	switch value := response.Data.(type) {
	case MessageCallbackData:
		callback = &value
		flags = value.Flags
	case *MessageCallbackData:
		if value != nil {
			callback = value
			flags = value.Flags
		}
	case ResponseEditData:
		flags = value.Flags
	case *ResponseEditData:
		if value != nil {
			flags = value.Flags
		}
	}
	if isComponentsV2(flags) {
		if response.Type == interaction_callback_type.DeferredChannelMessageWithSource || response.Type == interaction_callback_type.DeferredUpdateMessage {
			return nil, fmt.Errorf("set IS_COMPONENTS_V2 on the message edit after deferring, not on the deferred acknowledgement")
		}
		if response.Type == interaction_callback_type.UpdateMessage && callback != nil {
			// A type-7 callback edits an existing message and must clear its legacy fields too.
			data.Data = ResponseEditData{Flags: callback.Flags, Content: callback.Content, Embeds: callback.Embeds,
				Components: callback.Components, AllowedMentions: callback.AllowedMentions,
				Attachments: callback.Attachments, DiscordAttachments: callback.DiscordAttachments, RetainedAttachments: callback.RetainedAttachments}
		}
	}
	return json.Marshal(data)
}
