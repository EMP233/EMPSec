package security

import (
	"path/filepath"
	"testing"

	"empsec/internal/database"

	"go.uber.org/zap"
)

func TestAttachRBACStoreBootstrapsAdminPassword(t *testing.T) {
	db, err := database.NewDB(filepath.Join(t.TempDir(), "auth-bootstrap.db"), zap.NewNop())
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	manager := NewAuthManager(12)
	generated, err := manager.AttachRBACStore(db)
	if err != nil {
		t.Fatalf("AttachRBACStore: %v", err)
	}
	if generated == "" {
		t.Fatal("expected generated admin password on first bootstrap")
	}
	if !manager.CheckUserPassword("empsec", generated) {
		t.Fatal("generated password should authenticate admin")
	}

	second, err := manager.AttachRBACStore(db)
	if err != nil {
		t.Fatalf("AttachRBACStore second call: %v", err)
	}
	if second != "" {
		t.Fatalf("expected no password on second bootstrap, got %q", second)
	}
}

func TestAttachRBACStoreUsesConfiguredBootstrapPassword(t *testing.T) {
	db, err := database.NewDB(filepath.Join(t.TempDir(), "auth-fixed.db"), zap.NewNop())
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	manager := NewAuthManager(12)
	manager.SetBootstrapPassword("test-bootstrap-pwd-2026")
	generated, err := manager.AttachRBACStore(db)
	if err != nil {
		t.Fatalf("AttachRBACStore: %v", err)
	}
	if generated != "test-bootstrap-pwd-2026" {
		t.Fatalf("expected configured password, got %q", generated)
	}
	if !manager.CheckUserPassword("empsec", "test-bootstrap-pwd-2026") {
		t.Fatal("configured password should authenticate admin")
	}
	if manager.CheckUserPassword("empsec", "wrong-password") {
		t.Fatal("wrong password must not authenticate")
	}

	// An existing password is never overwritten, even when a different value is configured.
	second := NewAuthManager(12)
	second.SetBootstrapPassword("another-value")
	again, err := second.AttachRBACStore(db)
	if err != nil {
		t.Fatalf("AttachRBACStore second: %v", err)
	}
	if again != "" {
		t.Fatalf("expected no password on second bootstrap, got %q", again)
	}
	if !second.CheckUserPassword("empsec", "test-bootstrap-pwd-2026") {
		t.Fatal("existing admin password must not be overwritten by config")
	}
}
