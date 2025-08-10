package crypto

import "testing"

func TestDerivedKey(t *testing.T) {
	DerivedKey("123", "456", 123, "789")
}
