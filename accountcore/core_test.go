package accountcore

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryEnrol(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	if _, err := m.GetLinkBySubject(ctx, ConsoleNamespace, "c1"); !IsNotFound(err) {
		t.Fatalf("want NotFound, got %v", err)
	}
	l, err := m.ReserveLink(ctx, "A1", ConsoleNamespace, "c1", "k")
	if err != nil || l.State != StatePending {
		t.Fatalf("%+v %v", l, err)
	}
	if err := m.SetLinkPublicCode(ctx, l.LinkID, "x", ""); err == nil {
		t.Fatal("public code on pending link accepted")
	}
	if _, err := m.ReserveLink(ctx, "A2", ConsoleNamespace, "c1", "k"); err == nil {
		t.Fatal("duplicate subject accepted")
	}
	if st, err := m.ActivateLink(ctx, l.LinkID, "k"); err != nil || st != StateActive {
		t.Fatalf("%v %v", st, err)
	}
	if err := m.SetLinkPublicCode(ctx, l.LinkID, "ann_ps", ""); err != nil {
		t.Fatal(err)
	}
	got, err := m.GetActiveLinkByAccount(ctx, ConsoleNamespace, "A1")
	if err != nil || got.PublicCode != "ann_ps" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestMemoryVerifyPassword(t *testing.T) {
	m := NewMemory()
	m.AddAccount("ann@example.org", "pw", "A1", StatusActive)
	m.AddAccount("ban@example.org", "pw", "A2", 2)
	if id, _, err := m.VerifyPassword(context.Background(), "ann@example.org", "pw"); err != nil || id != "A1" {
		t.Fatalf("%q %v", id, err)
	}
	if id, st, err := m.VerifyPassword(context.Background(), "ban@example.org", "pw"); err != nil || id != "" || st != 2 {
		t.Fatalf("%q %d %v", id, st, err)
	}
	if _, _, err := m.VerifyPassword(context.Background(), "ann@example.org", "no"); err == nil {
		t.Fatal("bad password accepted")
	}
}

func TestNotConfigured(t *testing.T) {
	var c Core = NotConfigured{}
	if _, err := c.GetLinkBySubject(context.Background(), "a", "b"); !errors.Is(err, ErrNotConfigured) {
		t.Fatal(err)
	}
}
