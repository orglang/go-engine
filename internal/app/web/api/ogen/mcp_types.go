package ogen

// AnyDescRootRef is the API input model for identifying a Description by
// namespace and expected revision. It mirrors Any.Desc.RootRef from TypeSpec;
// Ogen does not generate it because it is used by the MCP input contract.
type AnyDescRootRef struct {
	DescNs AnyUniqsym   `json:"desc_ns"`
	DescRn OptAnyRevnum `json:"desc_rn,omitempty"`
}
