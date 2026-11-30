package core

import "testing"

func TestConvertRecsToRecMapRejectsDuplicateChannelPlaceholders(t *testing.T) {
	_, err := ConvertRecsToRecMap([]StructRec{
		{ChnlPH: "channel"},
		{ChnlPH: "channel"},
	})
	if err == nil {
		t.Fatal("expected duplicate channel placeholder error")
	}
}
