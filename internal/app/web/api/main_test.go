package api

import (
	"strings"
	"testing"
)

func testQualifiedNameValidation(t *testing.T, validate func(string) error) {
	t.Helper()

	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "simple", value: "alpha", valid: true},
		{name: "qualified", value: "alpha.beta_2", valid: true},
		{name: "hyphen", value: "alpha-beta", valid: true},
		{name: "qualified hyphen", value: "alpha.alpha-beta", valid: true},
		{name: "maximum length", value: strings.Repeat("a", 512), valid: true},
		{name: "empty", value: "", valid: false},
		{name: "empty segment", value: "alpha..beta", valid: false},
		{name: "whitespace", value: "alpha beta", valid: false},
		{name: "slash", value: "alpha/beta", valid: false},
		{name: "too long", value: strings.Repeat("a", 513), valid: false},
		{name: "long segment", value: strings.Repeat("a", 257), valid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validate(test.value)
			if test.valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func testNameValidation(t *testing.T, validate func(string) error) {
	t.Helper()

	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "simple", value: "alpha", valid: true},
		{name: "underscore", value: "alpha_2", valid: true},
		{name: "hyphen", value: "alpha-beta", valid: true},
		{name: "empty", value: "", valid: false},
		{name: "qualified", value: "alpha.beta", valid: false},
		{name: "whitespace", value: "alpha beta", valid: false},
		{name: "slash", value: "alpha/beta", valid: false},
		{name: "maximum length", value: strings.Repeat("a", 128), valid: true},
		{name: "too long", value: strings.Repeat("a", 129), valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validate(test.value)
			if test.valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestProcCreateDescriptionRequestValidate(t *testing.T) {
	testQualifiedNameValidation(t, func(value string) error {
		return (ProcCreateDescriptionRequest{DescNs: value}).Validate()
	})
}

func TestPoolCreateDescriptionRequestValidate(t *testing.T) {
	testQualifiedNameValidation(t, func(value string) error {
		return (PoolCreateDescriptionRequest{DescNs: value}).Validate()
	})
}
