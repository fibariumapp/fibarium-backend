package toncenter

// nft objects

type content struct {
	Domain string `json:"domain"`
}

type collectionContent struct {
	URI string `json:"uri"`
}

type collection struct {
	Address           string            `json:"address"`
	OwnerAddress      *string           `json:"owner_address"`
	LastTransactionLT string            `json:"last_transaction_lt"`
	NextItemIndex     string            `json:"next_item_index"`
	CollectionContent collectionContent `json:"collection_content"`
	DataHash          string            `json:"data_hash"`
	CodeHash          string            `json:"code_hash"`
}

type nftItem struct {
	Collection        collection `json:"collection"`
	Address           string     `json:"address"`
	Index             string     `json:"index"`
	CollectionAddress string     `json:"collection_address"`
	OwnerAddress      string     `json:"owner_address"`
	Content           content    `json:"content"`
	LastTransactionLT string     `json:"last_transaction_lt"`
	CodeHash          string     `json:"code_hash"`
	DataHash          string     `json:"data_hash"`
	Init              bool       `json:"init"`
}

type nftRoot struct {
	Items []nftItem `json:"nft_items"`
}

// jetton wallet objects
type jettonWallet struct {
	Address string `json:"address"`
	Owner   string `json:"owner"`
	Jetton  string `json:"jetton"`
	Balance uint64 `json:"balance"`
}

type jettonWalletRoot struct {
	Items []jettonWallet `json:"jetton_wallets"`
}
