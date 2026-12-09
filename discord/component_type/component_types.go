package component_type

const (
	ActionRow ComponentType = iota + 1
	Button
	StringSelect
	TextInput
	UserSelect
	RoleSelect
	MentionableSelect
	ChannelSelect
	Section
	TextDisplay
	Thumbnail
	MediaGallery
	File
	Separator
	Container ComponentType = 17
)

type ComponentType uint8
