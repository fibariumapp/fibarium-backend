package anton

type vmValueDesc struct {
	Name      string        `json:"name"`
	StackType string        `json:"stack_type"`
	Format    TLBType       `json:"format,omitempty"`
	Fields    TLBFieldsDesc `json:"struct_fields,omitempty"` // Format = "struct"
}

type GetMethodDesc struct {
	Name         string        `json:"name"`
	Arguments    []vmValueDesc `json:"arguments,omitempty"`
	ReturnValues []vmValueDesc `json:"return_values"`
	Optional     bool          `json:"optional"`
}
