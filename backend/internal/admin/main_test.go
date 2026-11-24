package admin

import (
	"context"
	"fmt"
	"os"
	"testing"
)

// TestMain menjalankan provisioning sekali sebelum uji lain, agar template role dibuat dari katalog (bukan
// tertahan oleh role uji). Uji integrasi membutuhkan database yang baru dimigrasi (lihat backend/README.md).
func TestMain(m *testing.M) {
	if os.Getenv("TEST_DATABASE_URL") != "" {
		t := &testing.T{}
		e := newEnvForMain(t)
		if e != nil {
			if _, err := e.svc.Provision(context.Background(), uniq("pertama")+"@uji.local", "Super Admin Uji"); err != nil {
				fmt.Fprintln(os.Stderr, "provisioning uji gagal:", err)
				os.Exit(1)
			}
		}
	}
	os.Exit(m.Run())
}

func TestProvisionIsIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	res, err := e.svc.Provision(ctx, "", "")
	if err != nil || res.AdminCreated || len(res.RolesCreated) != 0 {
		t.Fatalf("provisioning kedua harus tidak membuat apa pun: %+v %v", res, err)
	}
	for code, perms := range e.svc.cat.RoleTemplates {
		var n int
		if err := e.svc.pool.QueryRow(ctx, `SELECT count(*) FROM role_permissions rp JOIN roles r ON r.id = rp.role_id
			WHERE r.code = $1`, code).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != len(perms) {
			t.Errorf("izin %s %d, template %d", code, n, len(perms))
		}
	}
}
