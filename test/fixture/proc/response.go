package proc

import "orglang/go-engine/test/fixture"

type DescRef struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type DescResp struct {
	DescRef DescRef `json:"desc_ref"`
}

type TypeDefResp struct {
	TypeID  string  `json:"type_id"`
	DescRef DescRef `json:"desc_ref"`
}

type TermDeclResp struct {
	TermID  string  `json:"term_id"`
	DescRef DescRef `json:"desc_ref"`
}

type TypeDefSnap struct {
	TypeID  string      `json:"type_id"`
	DescRef DescRef     `json:"desc_ref"`
	Spec    TypeDefSpec `json:"spec"`
}

func NewDescRef(options ...fixture.Option[DescRef]) DescRef {
	ref := DescRef{DescID: "test-desc-1", DescRN: 1}
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithDescID(descID string) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescID = descID }
}

func WithDescRN(descRN int64) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescRN = descRN }
}

func NewDescResp(options ...fixture.Option[DescResp]) DescResp {
	response := DescResp{DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithDescRespRef(ref DescRef) fixture.Option[DescResp] {
	return func(response *DescResp) { response.DescRef = ref }
}

func NewTypeDefResp(options ...fixture.Option[TypeDefResp]) TypeDefResp {
	response := TypeDefResp{TypeID: "test-type-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTypeDefRespID(typeID string) fixture.Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.TypeID = typeID }
}

func WithTypeDefRespRef(ref DescRef) fixture.Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.DescRef = ref }
}

func NewTermDeclResp(options ...fixture.Option[TermDeclResp]) TermDeclResp {
	response := TermDeclResp{TermID: "test-term-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTermDeclRespID(termID string) fixture.Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.TermID = termID }
}

func WithTermDeclRespRef(ref DescRef) fixture.Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.DescRef = ref }
}

func NewTypeDefSnap(options ...fixture.Option[TypeDefSnap]) TypeDefSnap {
	snapshot := TypeDefSnap{
		TypeID:  "test-type-1",
		DescRef: NewDescRef(),
		Spec:    NewTypeDefSpec(),
	}
	for _, option := range options {
		option(&snapshot)
	}
	return snapshot
}

func WithTypeDefSnapID(typeID string) fixture.Option[TypeDefSnap] {
	return func(snapshot *TypeDefSnap) { snapshot.TypeID = typeID }
}

func WithTypeDefSnapDescRef(ref DescRef) fixture.Option[TypeDefSnap] {
	return func(snapshot *TypeDefSnap) { snapshot.DescRef = ref }
}

func WithTypeDefSnapSpec(spec TypeDefSpec) fixture.Option[TypeDefSnap] {
	return func(snapshot *TypeDefSnap) { snapshot.Spec = spec }
}
