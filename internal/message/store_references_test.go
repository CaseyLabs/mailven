package message

import "testing"

// Replies and forwards load the parent through Get, so it must carry References.
func TestGetLoadsReferences(t *testing.T) {
	s, accountID, inboxID := newBodyFailedTestStore(t)
	refs := `["a@example.com","b@example.com"]`

	if err := s.Create(&Message{ID: "m1", AccountID: accountID, FolderID: inboxID, UID: 1, References: refs}); err != nil {
		t.Fatal(err)
	}
	m, err := s.Get("m1")
	if err != nil || m == nil {
		t.Fatalf("get: message=%v err=%v", m, err)
	}
	if m.References != refs {
		t.Fatalf("References = %q, want %q", m.References, refs)
	}

	// A message without References still loads, with the field empty.
	if err := s.Create(&Message{ID: "m2", AccountID: accountID, FolderID: inboxID, UID: 2}); err != nil {
		t.Fatal(err)
	}
	if m, err = s.Get("m2"); err != nil || m == nil || m.References != "" {
		t.Fatalf("get without references: message=%v err=%v", m, err)
	}
}
