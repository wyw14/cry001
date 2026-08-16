package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry001/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, workspaceID string, filter SearchFilter) ([]domain.Card, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, workspaceID, actorID)
	cards, err := s.repo.ListCards(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Card, 0, len(cards))
	for _, card := range cards {
		if !domain.CanViewCard(actor, card, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(card.Title+" "+card.Body), query) {
			continue
		}
		if filter.AuthorID != "" && card.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && card.Status != filter.Status {
			continue
		}
		if filter.From != nil && card.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && card.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(card.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, card)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Card{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, workspaceID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, workspaceID, actorID)
	items, err := s.repo.ListActivities(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.CardID == "" {
			visible = append(visible, item)
			continue
		}
		card, err := s.repo.CardByID(ctx, item.CardID)
		if err != nil {
			continue
		}
		if !domain.CanViewCard(actor, card, &member) {
			continue
		}
		visible = append(visible, item)
	}
	return visible, nil
}

func (s *DiscoveryService) WorkspaceStats(ctx context.Context, actorID, workspaceID string, now time.Time) (domain.Stats, error) {
	cards, err := s.Search(ctx, actorID, workspaceID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleCards: len(cards)}
	for _, card := range cards {
		if card.Status == domain.CardPublished {
			stats.Published++
		}
		if card.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[card.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, card.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
