package discord

import (
	"fmt"
	"mime"
	"reflect"
	"strings"
)

func (data *WebhookRequest) GetMessageAttachments() []MessageAttachment { return data.Files }
func (data *WebhookRequest) SetDiscordAttachments(attachments []Attachment) {
	data.Attachments = attachments
}
func (data *ResponseEditData) GetRetainedAttachments() []Attachment { return data.RetainedAttachments }
func (data *MessageCallbackData) GetRetainedAttachments() []Attachment {
	return data.RetainedAttachments
}

func validateUploads(files []MessageAttachment) error {
	for i, file := range files {
		if file == nil || (reflect.ValueOf(file).Kind() == reflect.Ptr && reflect.ValueOf(file).IsNil()) {
			return fmt.Errorf("upload %d is nil", i)
		}
		name := file.GetFileName()
		if name == "" || strings.ContainsAny(name, "\r\n\x00") {
			return fmt.Errorf("upload %d has an invalid filename", i)
		}
		if file.GetContentType() != "" {
			if _, _, err := mime.ParseMediaType(file.GetContentType()); err != nil {
				return fmt.Errorf("upload %d has an invalid content type: %w", i, err)
			}
		}
	}
	return nil
}

func prepareAttachments(files []MessageAttachment, retained []Attachment) ([]Attachment, error) {
	if err := validateUploads(files); err != nil {
		return nil, err
	}
	attachments := make([]Attachment, 0, len(files)+len(retained))
	ids := make(map[Snowflake]bool, len(retained))
	names := make(map[string]bool, len(files)+len(retained))
	for _, a := range retained {
		if a.ID == 0 || uint64(a.ID) < uint64(len(files)) {
			return nil, fmt.Errorf("retained attachment ID %s is missing or collides with an upload", a.ID.String())
		}
		if ids[a.ID] {
			return nil, fmt.Errorf("duplicate retained attachment ID %s", a.ID.String())
		}
		ids[a.ID] = true
		if a.Filename != "" {
			names[a.Filename] = true
		}
		attachments = append(attachments, a)
	}
	for i, file := range files {
		name := file.GetFileName()
		if names[name] {
			return nil, fmt.Errorf("upload filename %q is already retained", name)
		}
		a := file.ToDiscordAttachment(Snowflake(i))
		attachments = append(attachments, a)
	}
	return attachments, nil
}
