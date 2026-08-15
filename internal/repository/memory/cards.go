package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry001/internal/domain"
)

func (s *Store) CreateCard(ctx context.Context, card domain.Card) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.cards[card.ID]; exists {
		return domain.ErrConflict
	}
	s.cards[card.ID] = cloneCard(card)
	return nil
}

func (s *Store) UpdateCard(ctx context.Context, card domain.Card) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.cards[card.ID]; !exists {
		return domain.ErrNotFound
	}
	s.cards[card.ID] = cloneCard(card)
	return nil
}

func (s *Store) CardByID(ctx context.Context, id string) (domain.Card, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Card{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	card, ok := s.cards[id]
	if !ok {
		return domain.Card{}, domain.ErrNotFound
	}
	return cloneCard(card), nil
}

func (s *Store) ListCards(ctx context.Context, workspaceID string) ([]domain.Card, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Card, 0, len(s.cards))
	for _, card := range s.cards {
		if card.WorkspaceID == workspaceID && card.DeletedAt == nil {
			items = append(items, cloneCard(card))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.cards[comment.CardID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.CardID] = append(s.comments[comment.CardID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, cardID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[cardID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.WorkspaceID] = append(s.activities[activity.WorkspaceID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, workspaceID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[workspaceID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
