package ogen

// AnyDescRootRef identifies a Description namespace and carries the caller's
// expected revision. The source TypeSpec model is Any.Desc.RootRef; ogen does
// not emit it because it is not reachable from an HTTP operation.
type AnyDescRootRef struct {
	DescNs AnyUniqsym `json:"desc_ns"`
	DescRn AnyRevnum  `json:"desc_rn"`
}
