package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry001/internal/domain"
)

type CardService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateCardInput struct {
	WorkspaceID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.CardVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewCardService(repo Repository, clock Clock, ids IDGenerator) *CardService {
	return &CardService{repo: repo, clock: clock, ids: ids}
}

func (s *CardService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateCardInput, meta RequestMeta) (domain.Card, error) {
	member, err := s.repo.Membership(ctx, in.WorkspaceID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Card{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Card{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.WorkspaceID, actorID, "card.create", meta.RequestID)
	cardID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		card := domain.Card{ID: s.ids.New(), WorkspaceID: in.WorkspaceID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.CardDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateCard(ctx, card); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), WorkspaceID: in.WorkspaceID, ActorID: actorID, CardID: card.ID, Kind: "card.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, WorkspaceID: in.WorkspaceID, Action: "card.create", TargetType: "card", TargetID: card.ID, RequestID: meta.RequestID, CreatedAt: now})
		return card.ID, nil
	})
	if err != nil {
		return domain.Card{}, err
	}
	return s.repo.CardByID(ctx, cardID)
}

func (s *CardService) Transition(ctx context.Context, actorID, cardID string, to domain.CardStatus, meta RequestMeta) (domain.Card, error) {
	card, err := s.repo.CardByID(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Card{}, err
	}
	member, _ := s.repo.Membership(ctx, card.WorkspaceID, actorID)
	if !domain.CanEditCard(actor, card, &member) || !card.CanTransition(to) {
		return domain.Card{}, domain.ErrForbidden
	}
	card.Status = to
	card.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateCard(ctx, card); err != nil {
		return domain.Card{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), WorkspaceID: card.WorkspaceID, ActorID: actorID, CardID: card.ID, Kind: "card." + string(to), CreatedAt: card.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, WorkspaceID: card.WorkspaceID, Action: "card.transition", TargetType: "card", TargetID: card.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: card.UpdatedAt})
	return card, nil
}
