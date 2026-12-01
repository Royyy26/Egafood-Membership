package admin

import (
	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/platform/httpx"
)

// Mount memasang endpoint admin tahap I-1 di bawah /api/v1 (dokumen 19 §3.2).
func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	limiter := httpx.NewRateLimiter(s.cfg.AuthRateLimitPerMin)

	r.Group(func(r chi.Router) {
		r.Use(limiter.Middleware)
		r.Post("/admin/auth/login", w(s.handleLogin))
		r.Post("/admin/auth/2fa/verify", w(s.handleVerify2FA))
		r.Post("/admin/auth/refresh", w(s.handleRefresh))
		r.Post("/admin/auth/invitations/accept", w(s.handleAcceptInvitation))
		r.Post("/admin/auth/local-password-reset", w(s.handleLocalPasswordReset))
	})

	r.Group(func(r chi.Router) {
		r.Use(s.Authenticate)
		r.Post("/admin/auth/logout", w(s.handleLogout))
		r.Get("/admin/me", w(s.handleMe))
		r.Get("/admin/reason-codes", w(s.handleReasonCodes))

		r.With(Require("approvals:view")).Get("/admin/approvals", w(s.handleListApprovals))
		r.With(Require("approvals:view")).Get("/admin/approvals/{approval_id}", w(s.handleGetApproval))
		// Izin checker diperiksa per action_type di dalam handler (dokumen 19 §5.2).
		r.Post("/admin/approvals/{approval_id}/approve", w(s.handleApprove))
		r.Post("/admin/approvals/{approval_id}/reject", w(s.handleReject))
		r.With(Require("approvals:view")).Post("/admin/approvals/{approval_id}/cancel", w(s.handleCancel))

		r.With(Require("settings:view")).Get("/admin/settings", w(s.handleListSettings))
		r.With(Require("settings:edit")).Put("/admin/settings/{key}", w(s.handlePutSetting))

		r.With(Require("audit_logs:view")).Get("/admin/audit-logs", w(s.handleListAudit))
		r.With(Require("audit_logs:view")).Get("/admin/audit-logs/facets", w(s.handleAuditFacets))

		r.With(Require("admin_users:view")).Get("/admin/users", w(s.handleListUsers))
		r.With(Require("admin_users:edit")).Post("/admin/users", w(s.handleCreateUser))
		r.With(Require("admin_users:edit")).Post("/admin/users/{admin_user_id}/invitation", w(s.handleReissueInvitation))
		r.With(Require("admin_users:edit")).Patch("/admin/users/{admin_user_id}", w(s.handleUpdateUser))
		r.With(Require("admin_users:view")).Get("/admin/roles", w(s.handleListRoles))
		r.With(Require("admin_users:edit")).Post("/admin/roles", w(s.handleCreateRole))
		r.With(Require("admin_users:edit")).Put("/admin/roles/{role_id}", w(s.handleUpdateRole))
		r.With(Require("admin_users:view")).Get("/admin/permissions", w(s.handleListPermissions))
	})
}
