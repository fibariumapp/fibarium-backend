package anton

type TLBFieldDesc struct {
	Name     string        `json:"name"`
	Type     string        `json:"tlb_type"`
	Format   TLBType       `json:"format,omitempty"`
	Fields   TLBFieldsDesc `json:"struct_fields,omitempty"` // Format = "struct"
	Optional bool          `json:"optional,omitempty"`
}

type TLBFieldsDesc []TLBFieldDesc

type OperationDesc struct {
	Name string        `json:"op_name"`
	Code string        `json:"op_code"`
	Type string        `json:"type,omitempty"`
	Body TLBFieldsDesc `json:"body"`
}
