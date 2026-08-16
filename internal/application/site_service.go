package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry015/internal/domain"
)

type SiteService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewSiteService(repo Repository, clock Clock, ids IDGenerator) *SiteService {
	return &SiteService{repo: repo, clock: clock, ids: ids}
}

func (s *SiteService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Site, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Site{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Site{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateSite(ctx, ws); err != nil {
		return domain.Site{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{SiteID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Site{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, SiteID: ws.ID, Action: "site.create", TargetType: "site", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *SiteService) Invite(ctx context.Context, actorID, siteID, email string, role domain.SiteRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, siteID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageSite(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), SiteID: siteID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, SiteID: siteID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *SiteService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{SiteID: invite.SiteID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *SiteService) TransferOwnership(ctx context.Context, actorID, siteID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, siteID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, siteID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	site, err := s.repo.SiteByID(ctx, siteID)
	if err != nil {
		return err
	}
	site.OwnerID = targetID
	site.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateSite(ctx, site); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, SiteID: siteID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
