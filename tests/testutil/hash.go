package testutil

// FakeHash is a deterministic stand-in for Argon2 in HTTP tests.
type FakeHash struct{}

func (FakeHash) Hash(plain string) (string, error) { return "h:" + plain, nil }
func (FakeHash) Verify(encoded, plain string) (bool, error) {
	return encoded == "h:"+plain, nil
}

// PlainHash is a deterministic stand-in for Argon2 in auth service tests.
type PlainHash struct{}

func (PlainHash) Hash(plain string) (string, error) { return "hash:" + plain, nil }
func (PlainHash) Verify(encoded, plain string) (bool, error) {
	return encoded == "hash:"+plain, nil
}
