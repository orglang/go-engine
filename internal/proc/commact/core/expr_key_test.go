package core

import (
	"strings"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestExprContentKeyIncludesDataContinuation(t *testing.T) {
	label := symbol.New("accepted")
	base := DataSpec{
		CommChnlPH: symbol.New("conn"),
		DataExpr:   label,
		ContExpr:   CloseSpec{ContChnlPH: symbol.New("left")},
	}
	changed := DataSpec{
		CommChnlPH: base.CommChnlPH,
		DataExpr:   label,
		ContExpr:   CloseSpec{ContChnlPH: symbol.New("right")},
	}

	baseKey, _, err := ExprContentKey(base)
	if err != nil {
		t.Fatal(err)
	}
	changedKey, _, err := ExprContentKey(changed)
	if err != nil {
		t.Fatal(err)
	}
	if baseKey == changedKey {
		t.Fatal("different label continuations produced the same content key")
	}
	changedValue := DataSpec{
		CommChnlPH: base.CommChnlPH,
		DataExpr:   symbol.New("rejected"),
		ContExpr:   base.ContExpr,
	}
	changedValueKey, _, err := ExprContentKey(changedValue)
	if err != nil {
		t.Fatal(err)
	}
	if baseKey == changedValueKey {
		t.Fatal("different label values produced the same content key")
	}
}

func TestExprContentKeyPreservesCaseMatchOrderAndDuplicates(t *testing.T) {
	leftLabel := symbol.New("left")
	rightLabel := symbol.New("right")
	left := CaseSpec{
		CommChnlPH: symbol.New("conn"),
		MatchExprs: []MatchSpec{
			{PatExpr: leftLabel, ContExpr: CloseSpec{ContChnlPH: symbol.New("left")}},
			{PatExpr: leftLabel, ContExpr: CloseSpec{ContChnlPH: symbol.New("right")}},
		},
	}
	right := CaseSpec{
		CommChnlPH: symbol.New("conn"),
		MatchExprs: []MatchSpec{
			{PatExpr: leftLabel, ContExpr: CloseSpec{ContChnlPH: symbol.New("right")}},
			{PatExpr: rightLabel, ContExpr: CloseSpec{ContChnlPH: symbol.New("left")}},
		},
	}

	leftKey, leftJSON, err := ExprContentKey(left)
	if err != nil {
		t.Fatal(err)
	}
	rightKey, rightJSON, err := ExprContentKey(right)
	if err != nil {
		t.Fatal(err)
	}
	if leftKey == rightKey || string(leftJSON) == string(rightJSON) {
		t.Fatal("reordered case matches must produce different content keys")
	}
}

func TestExprContentKeySerializesEveryVariant(t *testing.T) {
	cont := CloseSpec{ContChnlPH: symbol.New("next")}
	procTermQN := uniqsym.New(symbol.New("process"))
	specs := []struct {
		spec ExprSpec
		kind string
	}{
		{CloseSpec{ContChnlPH: symbol.New("end")}, "close"},
		{WaitSpec{ContChnlPH: symbol.New("conn"), ContExpr: cont}, "wait"},
		{SendSpec{CommChnlPH: symbol.New("conn"), ValChnlPH: symbol.New("value")}, "send"},
		{RecvSpec{CommChnlPH: symbol.New("conn"), NewChnlPH: symbol.New("new"), ContExpr: cont}, "recv"},
		{DataSpec{CommChnlPH: symbol.New("conn"), DataExpr: symbol.New("label"), ContExpr: cont}, "data"},
		{CaseSpec{CommChnlPH: symbol.New("conn"), MatchExprs: []MatchSpec{{PatExpr: symbol.New("label"), ContExpr: cont}}}, "case"},
		{LinkSpec{ProcTermQN: procTermQN, X: symbol.New("x"), Ys: []symbol.ADT{symbol.New("y")}}, "link"},
		{FwdSpec{CommChnlPH: symbol.New("conn"), ContChnlPH: symbol.New("next")}, "fwd"},
		{CallSpec{CommChnlPH: symbol.New("conn"), NewChnlPH: symbol.New("new"), ProcTermQN: procTermQN, ValChnlPHs: []symbol.ADT{symbol.New("value")}, ContExpr: cont}, "call"},
		{SpawnSpec{CommChnlPH: symbol.New("conn"), ProcTermQN: procTermQN, NewChnlPHs: []symbol.ADT{symbol.New("new")}, ContExpr: cont}, "spawn"},
		{AcqureSpec{CommChnlPH: symbol.New("conn"), ContExpr: cont}, "acquire"},
		{AcceptSpec{CommChnlPH: symbol.New("conn"), ContExpr: cont}, "accept"},
		{DetachSpec{CommChnlPH: symbol.New("conn")}, "detach"},
		{ReleaseSpec{CommChnlPH: symbol.New("conn")}, "release"},
	}
	for _, tc := range specs {
		_, data, err := ExprContentKey(tc.spec)
		if err != nil {
			t.Fatalf("%s: %v", tc.kind, err)
		}
		if !strings.Contains(string(data), `"kind":"`+tc.kind+`"`) {
			t.Fatalf("%s: missing discriminator in %s", tc.kind, data)
		}
	}
}

func TestLinkRecCarriesResolvedIdentities(t *testing.T) {
	var _ ExprRec = LinkRec{}
	x, y := identity.New(), identity.New()
	rec := LinkRec{ProcTermQN: uniqsym.New(symbol.New("process")), X: x, Ys: []identity.ADT{y}}
	if rec.X != x || len(rec.Ys) != 1 || rec.Ys[0] != y {
		t.Fatalf("unexpected resolved LinkRec: %#v", rec)
	}
}

func TestInlineExpressionContentKeysAreTyped(t *testing.T) {
	value := symbol.New("accepted")
	dataKey, _, err := DataExprContentKey(value)
	if err != nil {
		t.Fatal(err)
	}
	patternKey, _, err := PatExprContentKey(value)
	if err != nil {
		t.Fatal(err)
	}
	if dataKey != patternKey {
		t.Fatal("identical symbol values must have the same content key for data and patterns")
	}
}
