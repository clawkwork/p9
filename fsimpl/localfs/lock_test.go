package localfs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hugelgupf/p9/p9"
)

// TestLockExclusion verifies advisory locking: two opened handles to the same
// file (each its own fd, as distinct clients get) exclude each other, a
// contended lock reports Blocked rather than blocking or erroring, and Unlock
// releases so the second holder can then acquire — a regression test for the
// previous Unlock, which ran LOCK_EX and never released.
func TestLockExclusion(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	att := Attacher(root)
	openHandle := func(who string) p9.File {
		r, err := att.Attach()
		if err != nil {
			t.Fatalf("%s attach: %v", who, err)
		}
		_, f, err := r.Walk([]string{"lock"})
		if err != nil {
			t.Fatalf("%s walk: %v", who, err)
		}
		if _, _, err := f.Open(p9.ReadWrite); err != nil {
			t.Fatalf("%s open: %v", who, err)
		}
		return f
	}

	a := openHandle("a")
	defer a.Close()
	b := openHandle("b")
	defer b.Close()

	if st, err := a.Lock(0, p9.WriteLock, 0, 0, 0, "a"); err != nil || st != p9.LockStatusOK {
		t.Fatalf("a acquire: status=%v err=%v, want OK", st, err)
	}
	if st, err := b.Lock(0, p9.WriteLock, 0, 0, 0, "b"); err != nil || st != p9.LockStatusBlocked {
		t.Fatalf("b while a holds: status=%v err=%v, want Blocked", st, err)
	}
	if st, err := a.Lock(0, p9.Unlock, 0, 0, 0, "a"); err != nil || st != p9.LockStatusOK {
		t.Fatalf("a release: status=%v err=%v, want OK", st, err)
	}
	if st, err := b.Lock(0, p9.WriteLock, 0, 0, 0, "b"); err != nil || st != p9.LockStatusOK {
		t.Fatalf("b after a released: status=%v err=%v, want OK (Unlock did not release?)", st, err)
	}
}
