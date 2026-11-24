package integration

import (
	"fmt"

	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/integration/accurate/fixture"
	"egafood-membership/backend/internal/platform/config"
)

// NewAdapter memilih adapter sesuai ACCURATE_MODE (dokumen 17 §5.2). Mode http ditolak config sampai I-7.
func NewAdapter(cfg *config.Config) (accurate.Adapter, error) {
	switch cfg.AccurateMode {
	case "fixture":
		d, err := fixture.Load(cfg.AccurateFixtureFile)
		if err != nil {
			return nil, err
		}
		return fixture.New(d, cfg.AdminWebBaseURL, nil), nil
	}
	return nil, fmt.Errorf("ACCURATE_MODE %q belum didukung", cfg.AccurateMode)
}
