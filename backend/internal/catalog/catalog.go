// Package catalog membaca katalog izin dan template role dari api/permissions.yaml (dokumen 19 §5).
package catalog

import (
	"fmt"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"

	"egafood-membership/backend/api"
)

type Catalog struct {
	Permissions       map[string]string   // kode → deskripsi
	CheckerPermission map[string]string   // action_type → izin checker
	RoleTemplates     map[string][]string // kode role → izin
	RoleTemplateNames map[string]string   // kode role → nama tampilan
}

var permPattern = regexp.MustCompile(`^[a-z_.]+:[a-z_]+$`)

// Load membaca katalog yang disematkan dan memeriksa konsistensinya.
func Load() (*Catalog, error) { return Parse(api.PermissionsYAML) }

func Parse(b []byte) (*Catalog, error) {
	var raw struct {
		Permissions       map[string]string   `yaml:"permissions"`
		CheckerPermission map[string]string   `yaml:"approval_checker_permission"`
		RoleTemplates     map[string][]string `yaml:"role_templates"`
		RoleTemplateNames map[string]string   `yaml:"role_template_names"`
	}
	if err := yaml.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("permissions.yaml: %w", err)
	}
	c := &Catalog{raw.Permissions, raw.CheckerPermission, raw.RoleTemplates, raw.RoleTemplateNames}
	if len(c.Permissions) == 0 {
		return nil, fmt.Errorf("permissions.yaml: katalog izin kosong")
	}
	for code := range c.Permissions {
		if !permPattern.MatchString(code) {
			return nil, fmt.Errorf("permissions.yaml: kode izin tidak sah %q", code)
		}
	}
	for at, p := range c.CheckerPermission {
		if _, ok := c.Permissions[p]; !ok {
			return nil, fmt.Errorf("permissions.yaml: izin checker %s untuk %s tidak ada di katalog", p, at)
		}
	}
	for role, perms := range c.RoleTemplates {
		if c.RoleTemplateNames[role] == "" {
			return nil, fmt.Errorf("permissions.yaml: template %s belum punya nama tampilan", role)
		}
		for _, p := range perms {
			if _, ok := c.Permissions[p]; !ok {
				return nil, fmt.Errorf("permissions.yaml: template %s memakai izin tak dikenal %s", role, p)
			}
		}
	}
	return c, nil
}

// Codes mengembalikan semua kode izin terurut.
func (c *Catalog) Codes() []string {
	out := make([]string, 0, len(c.Permissions))
	for k := range c.Permissions {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TemplateCodes mengembalikan kode template role terurut.
func (c *Catalog) TemplateCodes() []string {
	out := make([]string, 0, len(c.RoleTemplates))
	for k := range c.RoleTemplates {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ActionTypesFor mengembalikan action_type yang bisa diputuskan pemegang izin tertentu.
func (c *Catalog) ActionTypesFor(has func(string) bool) []string {
	var out []string
	for at, p := range c.CheckerPermission {
		if has(p) {
			out = append(out, at)
		}
	}
	sort.Strings(out)
	return out
}
