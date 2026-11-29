package credential

import "testing"

func TestInsecureReturnsAnotherStore(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	if err := store.Insecure().Save(ctx, profileA, testLogin()); err != nil || f.protection(t) != protectionNone {
		t.Errorf("%q, %v", f.protection(t), err)
	}
	if err := store.Save(ctx, profileA, testLogin()); err != nil || f.protection(t) != protectionKeychain {
		t.Errorf("the original store changed: %q, %v", f.protection(t), err)
	}
}
