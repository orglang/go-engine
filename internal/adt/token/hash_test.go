package token

import "testing"

func TestHashOf(t *testing.T) {
	value := New("bearer-token")
	hash := HashOf(value)
	if hash == (Hash{}) {
		t.Fatal("HashOf() returned a zero hash")
	}
	if HashOf(value) != hash {
		t.Fatal("HashOf() is not deterministic")
	}
	if HashOf(New("another-token")) == hash {
		t.Fatal("different tokens produced the same hash")
	}
}
