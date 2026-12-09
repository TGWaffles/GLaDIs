package discord

type UnfurledMediaItem struct {
	URL                 string               `json:"url"`
	ProxyURL            string               `json:"proxy_url,omitempty"`
	Height              *int                 `json:"height,omitempty"`
	Width               *int                 `json:"width,omitempty"`
	Placeholder         string               `json:"placeholder,omitempty"`
	PlaceholderVersion  *int                 `json:"placeholder_version,omitempty"`
	ContentType         string               `json:"content_type,omitempty"`
	Flags               *int                 `json:"flags,omitempty"`
	ContentScanMetadata *ContentScanMetadata `json:"content_scan_metadata,omitempty"`
	AttachmentID        *Snowflake           `json:"attachment_id,omitempty"`
}

type ContentScanMetadata struct {
	Flags int `json:"flags"`
}
