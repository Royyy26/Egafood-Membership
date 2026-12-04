package members

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Profile: MemberProfile kontrak. Tanpa QR (03 §12).
type Profile struct {
	ID               uuid.UUID    `json:"id"`
	MembershipNumber string       `json:"membership_number"`
	Name             string       `json:"name"`
	PhoneMasked      string       `json:"phone_masked"`
	Email            *string      `json:"email"`
	Category         string       `json:"category"`
	CategoryName     string       `json:"category_name"` // nama tampilan dari member_categories (dokumen 51 KM-4)
	AccountStatus    string       `json:"account_status"`
	CompanyName      *string      `json:"company_name"`
	PICName          *string      `json:"pic_name"`
	Address          *string      `json:"address"`
	Area             *string      `json:"distribution_area"`
	JoinedAt         time.Time    `json:"joined_at"`
	Links            linksSummary `json:"customer_links_summary"`
}

type linksSummary struct {
	Linked          int `json:"linked"`
	Pending         int `json:"pending"`
	WaitingDocument int `json:"waiting_document"`
	Suspended       int `json:"suspended"`
}

// MaskPhone: "+6281211000001" → "+62812••••0001" (kontrak MemberProfile.phone_masked).
func MaskPhone(p string) string {
	if len(p) <= 10 {
		return strings.Repeat("•", len(p))
	}
	return p[:6] + strings.Repeat("•", 4) + p[len(p)-4:]
}

func (s *Service) profile(ctx context.Context, q db.Q, userID int64) (*Profile, error) {
	p := &Profile{}
	var ph string
	err := q.QueryRow(ctx, `SELECT u.public_id, ms.membership_number, u.name, u.phone_e164, u.email, ms.category,
		  (SELECT c.name FROM member_categories c WHERE c.code = ms.category), u.account_status, ms.company_name, ms.pic_name, ms.address, ms.distribution_area, ms.joined_at,
		  count(*) FILTER (WHERE m.status = 'LINKED'), count(*) FILTER (WHERE m.status = 'PENDING_VERIFICATION'),
		  count(*) FILTER (WHERE m.status = 'WAITING_MEMBER_DOCUMENT'), count(*) FILTER (WHERE m.status = 'SUSPENDED')
		FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
		LEFT JOIN membership_customer_mappings m ON m.membership_id = ms.id
		WHERE u.id = $1 GROUP BY u.id, ms.id`, userID).Scan(&p.ID, &p.MembershipNumber, &p.Name, &ph, &p.Email, &p.Category, &p.CategoryName,
		&p.AccountStatus, &p.CompanyName, &p.PICName, &p.Address, &p.Area, &p.JoinedAt,
		&p.Links.Linked, &p.Links.Pending, &p.Links.WaitingDocument, &p.Links.Suspended)
	p.PhoneMasked = MaskPhone(ph)
	p.JoinedAt = p.JoinedAt.UTC()
	return p, err
}

func (s *Service) handleProfile(w http.ResponseWriter, r *http.Request) error {
	p, err := s.profile(r.Context(), s.pool, MemberFrom(r.Context()).UserID)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, p, nil)
	return nil
}
