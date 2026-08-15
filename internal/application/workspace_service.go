package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry001/internal/domain"
)

type WorkspaceService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewWorkspaceService(repo Repository, clock Clock, ids IDGenerator) *WorkspaceService {
	return &WorkspaceService{repo: repo, clock: clock, ids: ids}
}

func (s *WorkspaceService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Workspace, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Workspace{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Workspace{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateWorkspace(ctx, ws); err != nil {
		return domain.Workspace{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{WorkspaceID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Workspace{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, WorkspaceID: ws.ID, Action: "workspace.create", TargetType: "workspace", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *WorkspaceService) Invite(ctx context.Context, actorID, workspaceID, email string, role domain.WorkspaceRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, workspaceID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageWorkspace(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), WorkspaceID: workspaceID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, WorkspaceID: workspaceID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *WorkspaceService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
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
	return s.repo.UpsertMembership(ctx, domain.Membership{WorkspaceID: invite.WorkspaceID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *WorkspaceService) TransferOwnership(ctx context.Context, actorID, workspaceID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, workspaceID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	workspace, err := s.repo.WorkspaceByID(ctx, workspaceID)
	if err != nil {
		return err
	}
	workspace.OwnerID = targetID
	workspace.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateWorkspace(ctx, workspace); err != nil {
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
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, WorkspaceID: workspaceID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
