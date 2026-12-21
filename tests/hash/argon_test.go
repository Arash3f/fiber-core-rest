package hash_test

import (
	"testing"

	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/hash"
)

func TestArgonRoundTrip(t *testing.T) {
	h := hash.New(config.Argon{Memory: 16, Iterations: 1, Parallelism: 1})
	encoded, err := h.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := h.Verify(encoded, "correct horse")
	if err != nil || !ok {
		t.Fatalf("verify ok=%v err=%v", ok, err)
	}
	ok, err = h.Verify(encoded, "wrong")
	if err != nil || ok {
		t.Fatalf("expected mismatch, ok=%v err=%v", ok, err)
	}
}
