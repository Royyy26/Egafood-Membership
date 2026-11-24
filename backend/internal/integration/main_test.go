package integration

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
)

// TestMain menjalankan provisioning (idempoten, berkunci) sebelum uji membuat role uji, agar template role
// tetap terbentuk walau paket ini berjalan lebih dulu atau bersamaan dengan uji paket admin.
func TestMain(m *testing.M) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		if err := provision(url); err != nil {
			fmt.Fprintln(os.Stderr, "provisioning uji gagal:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func provision(url string) error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	cat, err := catalog.Load()
	if err != nil {
		return err
	}
	adm, err := admin.New(pool, testConfig(), cat)
	if err != nil {
		return err
	}
	_, err = adm.Provision(ctx, uniq("pertama")+"@uji.local", "Super Admin Uji")
	return err
}
