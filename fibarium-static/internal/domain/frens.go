package domain

import (
	"encoding/json"
)

type NftMetadata struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Image       string          `json:"image"`
	Attributes  json.RawMessage `json:"attributes"`
	Index       uint64          `json:"-"`
}

type NftCoverMetadata struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Image       string   `json:"image"`
	CoverImage  string   `json:"cover_image"`
	SocialLinks []string `json:"social_links"`
}
