package domain

import (
	"strconv"
)

type NFTItemDataRequest struct {
	MinterAddress string
	OwnerAddress  string
	Limit         uint32
	Offset        uint32
}

func (n *NFTItemDataRequest) GetLimit() string {
	if n.Limit == 0 {
		return "100"
	}

	return strconv.Itoa(int(n.Limit))
}

func (n *NFTItemDataRequest) GetOffset() string {
	return strconv.Itoa(int(n.Offset))
}

type NFTItemData struct {
	MinterAddress string
	ItemAddress   string
	OwnerAddress  string
}

type Jetton struct {
	TokenAddress string
	OwnerAddress string
	Balance      uint64
}
