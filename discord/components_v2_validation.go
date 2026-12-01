package discord

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"unicode/utf16"

	"github.com/tgwaffles/gladis/discord/component_type"
)

type v2ComponentValidation struct {
	count      int
	textLength int
	ids        map[uint32]bool
	customIDs  map[string]bool
}

func verifyV2Component(component MessageComponent) error {
	validation := newV2ComponentValidation()
	return validation.verify(component)
}

func newV2ComponentValidation() *v2ComponentValidation {
	return &v2ComponentValidation{ids: make(map[uint32]bool), customIDs: make(map[string]bool)}
}

func isNilComponent(component MessageComponent) bool {
	return component == nil || (reflect.ValueOf(component).Kind() == reflect.Ptr && reflect.ValueOf(component).IsNil())
}

func (v *v2ComponentValidation) verify(component MessageComponent) error {
	if isNilComponent(component) {
		return fmt.Errorf("component must not be nil")
	}
	v.count++
	if v.count > 40 {
		return fmt.Errorf("component tree exceeds 40 components")
	}
	var id uint32
	switch c := component.(type) {
	case *Container:
		id = c.ID
		if len(c.Components) == 0 {
			return fmt.Errorf("container needs at least one component")
		}
		if c.AccentColor != nil && (*c.AccentColor < 0 || *c.AccentColor > 0xffffff) {
			return fmt.Errorf("container accent_color must be between 0 and 0xFFFFFF")
		}
		if err := v.children(c.Components, component_type.ActionRow, component_type.Section, component_type.TextDisplay, component_type.MediaGallery, component_type.File, component_type.Separator); err != nil {
			return fmt.Errorf("container: %w", err)
		}
	case *Section:
		id = c.ID
		if len(c.Components) < 1 || len(c.Components) > 3 {
			return fmt.Errorf("section needs 1–3 text displays")
		}
		if err := v.children(c.Components, component_type.TextDisplay); err != nil {
			return fmt.Errorf("section: %w", err)
		}
		if err := v.children([]MessageComponent{c.Accessory}, component_type.Button, component_type.Thumbnail); err != nil {
			return fmt.Errorf("section accessory: %w", err)
		}
	case *TextDisplay:
		id = c.ID
		n := componentTextLength(c.Content)
		if n < 1 || n > 4000 {
			return fmt.Errorf("text display content must contain 1–4000 characters")
		}
		v.textLength += n
		if v.textLength > 4000 {
			return fmt.Errorf("combined text displays exceed 4000 characters")
		}
	case *Thumbnail:
		id = c.ID
		if err := verifyMedia(c.Media, c.Description, false); err != nil {
			return fmt.Errorf("thumbnail: %w", err)
		}
	case *MediaGallery:
		id = c.ID
		if len(c.Items) < 1 || len(c.Items) > 10 {
			return fmt.Errorf("media gallery needs 1–10 items")
		}
		for i, item := range c.Items {
			if err := verifyMedia(item.Media, item.Description, false); err != nil {
				return fmt.Errorf("media gallery item %d: %w", i, err)
			}
		}
	case *File:
		id = c.ID
		if err := verifyMedia(c.File, nil, true); err != nil {
			return fmt.Errorf("file: %w", err)
		}
	case *Separator:
		id = c.ID
		if c.Spacing != 0 && c.Spacing != SeparatorSpacingSmall && c.Spacing != SeparatorSpacingLarge {
			return fmt.Errorf("separator spacing must be 1 or 2")
		}
	case *ActionRow:
		// Inside a V2 message, a row contains buttons or one select, never modal text inputs.
		if len(c.Components) < 1 || len(c.Components) > 5 {
			return fmt.Errorf("action row needs 1–5 buttons or one select")
		}
		for _, child := range c.Components {
			if isNilComponent(child) {
				return fmt.Errorf("action row child must not be nil")
			}
			if child.Type() != component_type.Button && len(c.Components) != 1 {
				return fmt.Errorf("a select must be the only component in its action row")
			}
		}
		if err := v.children(c.Components, component_type.Button, component_type.StringSelect, component_type.UserSelect, component_type.RoleSelect, component_type.MentionableSelect, component_type.ChannelSelect); err != nil {
			return fmt.Errorf("action row: %w", err)
		}
	case *Button:
		if err := c.Verify(); err != nil {
			return err
		}
		if c.CustomId != nil {
			return v.customID(*c.CustomId)
		}
	case *SelectMenu:
		if err := c.Verify(); err != nil {
			return err
		}
		return v.customID(c.CustomId)
	default:
		return component.Verify()
	}
	if id != 0 {
		if v.ids[id] {
			return fmt.Errorf("duplicate component id %d", id)
		}
		v.ids[id] = true
	}
	return nil
}

func (v *v2ComponentValidation) children(components []MessageComponent, allowed ...component_type.ComponentType) error {
	for i, c := range components {
		if isNilComponent(c) {
			return fmt.Errorf("component %d must not be nil", i)
		}
		valid := false
		for _, kind := range allowed {
			if c.Type() == kind {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("component %d has disallowed type %d", i, c.Type())
		}
		if err := v.verify(c); err != nil {
			return fmt.Errorf("component %d: %w", i, err)
		}
	}
	return nil
}

func componentTextLength(text string) int { return len(utf16.Encode([]rune(text))) }

func verifyMedia(media UnfurledMediaItem, description *string, attachmentOnly bool) error {
	if description != nil && componentTextLength(*description) > 1024 {
		return fmt.Errorf("description exceeds 1024 characters")
	}
	if strings.HasPrefix(media.URL, "attachment://") {
		if strings.TrimSpace(strings.TrimPrefix(media.URL, "attachment://")) == "" {
			return fmt.Errorf("attachment URL needs a filename")
		}
		return nil
	}
	if attachmentOnly {
		return fmt.Errorf("file URL must use attachment://")
	}
	u, err := url.Parse(media.URL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("media URL must use http(s):// or attachment://")
	}
	return nil
}

func (v *v2ComponentValidation) customID(id string) error {
	if componentTextLength(id) < 1 || componentTextLength(id) > 100 {
		return fmt.Errorf("custom_id must contain 1–100 characters")
	}
	if v.customIDs[id] {
		return fmt.Errorf("duplicate custom_id %q", id)
	}
	v.customIDs[id] = true
	return nil
}

// VerifyComponentsV2Message shares counters across top-level components so two
// individually valid containers cannot exceed Discord's per-message limits.
func VerifyComponentsV2Message(content *string, embeds []Embed, components []MessageComponent) error {
	if content != nil && *content != "" || len(embeds) > 0 {
		return fmt.Errorf("Components V2 messages cannot include content or embeds")
	}
	v := newV2ComponentValidation()
	return v.children(components, component_type.ActionRow, component_type.Section, component_type.TextDisplay, component_type.MediaGallery, component_type.File, component_type.Separator, component_type.Container)
}
