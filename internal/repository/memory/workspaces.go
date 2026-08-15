package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry001/internal/domain"
)

func (s *Store) CreateWorkspace(ctx context.Context, ws domain.Workspace) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.workspaces[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.workspaces[ws.ID] = ws
	return nil
}

func (s *Store) UpdateWorkspace(ctx context.Context, ws domain.Workspace) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.workspaces[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.workspaces[ws.ID] = ws
	return nil
}

func (s *Store) WorkspaceByID(ctx context.Context, id string) (domain.Workspace, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Workspace{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.workspaces[id]
	if !ok {
		return domain.Workspace{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListWorkspaces(ctx context.Context) ([]domain.Workspace, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Workspace, 0, len(s.workspaces))
	for _, ws := range s.workspaces {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.WorkspaceID] == nil {
		s.members[member.WorkspaceID] = map[string]domain.Membership{}
	}
	s.members[member.WorkspaceID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, workspaceID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[workspaceID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, workspaceID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[workspaceID]))
	for _, member := range s.members[workspaceID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, workspaceID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[workspaceID][fromID]
	to, toOK := s.members[workspaceID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.workspaces[workspaceID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[workspaceID][fromID] = from
	s.members[workspaceID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, workspaceID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.WorkspaceID == workspaceID {
			items = append(items, invite)
		}
	}
	return items, nil
}
