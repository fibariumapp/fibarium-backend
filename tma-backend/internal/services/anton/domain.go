package anton

type address struct {
	Hex    string `json:"hex"`
	Base64 string `json:"base64"`
}

type getMethodExecution struct {
	Name         string        `json:"name,omitempty"`
	Error        string        `json:"error,omitempty"`
	Arguments    []vmValueDesc `json:"arguments,omitempty"`
	Receives     []any         `json:"receives,omitempty"`
	ReturnValues []vmValueDesc `json:"return_values,omitempty"`
	Returns      []any         `json:"returns,omitempty"`
}

type root struct {
	Results []message `json:"results"`
	Total   uint32    `json:"total"`
}

type message struct {
	ExecutedGetMethods map[string][]getMethodExecution `json:"executed_get_methods,omitempty"`
	Address            address                         `json:"address"`
	OwnerAddress       address                         `json:"owner_address,omitempty"`
	MinterAddress      address                         `json:"minter_address,omitempty"`
	Status             string                          `json:"status"`
	NFTContentData
	LastTxHash []byte   `json:"last_tx_hash"`
	Types      []string `json:"types,omitempty"`
	Shard      int64    `json:"shard"`
	Balance    float64  `json:"balance"`
	LastTxLT   uint64   `json:"last_tx_lt"`
	Workchain  int32    `json:"workchain"`
	BlockSeqNo uint32   `json:"block_seq_no"`
	IsActive   bool     `json:"is_active"`
}

type NFTContentData struct {
	ContentURI         string `ch:"type:String" bun:",nullzero" json:"content_uri,omitempty"`
	ContentName        string `ch:"type:String" bun:",nullzero" json:"content_name,omitempty"`
	ContentDescription string `ch:"type:String" bun:",nullzero" json:"content_description,omitempty"`
	ContentImage       string `ch:"type:String" bun:",nullzero" json:"content_image,omitempty"`
	ContentImageData   []byte `ch:"type:String" bun:",nullzero" json:"content_image_data,omitempty"`
}
