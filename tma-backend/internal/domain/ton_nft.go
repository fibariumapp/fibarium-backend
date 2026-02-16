package domain

import (
	"time"

	"fibarium/go-kit/pkg/network"
)

type FibariumFrensRarity string

var (
	FibariumFrensRarityCopper FibariumFrensRarity = "copper"
	FibariumFrensRaritySilver FibariumFrensRarity = "silver"
	FibariumFrensRarityGold   FibariumFrensRarity = "gold"
)

type NftCollection struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	Address   string
	Name      string
	Metadata  []byte
	ID        uint32
	ChainID   network.ChainID
	IsActive  bool
}

type FibariumFrensNftItem struct {
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Address         string
	OwnerAddress    string
	Name            string
	Image           string
	Description     string
	Rarity          FibariumFrensRarity
	Attributes      []byte
	Index           uint64
	ID              uint32
	NftCollectionID uint32
	ChainID         network.ChainID
	IsActive        bool
}

type ChangeFibariumFrensOwnership struct {
	ItemAddress      string
	NewOwnerAddress  string
	PrevOwnerAddress string
	Index            uint64
}

type NftAttribute struct {
	TraitType string `json:"trait_type"`
	Value     string `json:"value"`
}

type GetFibariumFrensRequest struct {
	OwnerAddress string
	ItemAddress  string
	Index        uint64
}
