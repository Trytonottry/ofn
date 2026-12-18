package identity

import (
	"strings"
	"testing"
)

func TestDomainIDRoundTrip(t *testing.T) {
	id, err := NewDomainID()
	if err != nil {
		t.Fatalf("NewDomainID() error = %v", err)
	}

	parsed, err := ParseDomainID(id.String())
	if err != nil {
		t.Fatalf("ParseDomainID() error = %v", err)
	}
	if parsed != id {
		t.Fatal("parsed Domain ID does not match original")
	}
}

func TestParseDomainIDRejectsInvalidInput(t *testing.T) {
	tests := []string{
		"",
		"abcd",
		strings.Repeat("z", 64),
		strings.Repeat("0", 63),
		strings.Repeat("0", 66),
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseDomainID(input); err == nil {
				t.Fatal("ParseDomainID() accepted invalid input")
			}
		})
	}
}
