package domain

import "time"

type CardVisibility string

const (
	VisibilityPublic    CardVisibility = "public"
	VisibilityWorkspace CardVisibility = "workspace"
	VisibilityPrivate   CardVisibility = "private"
)

type CardStatus string

const (
	CardDraft     CardStatus = "draft"
	CardPublished CardStatus = "published"
	CardArchived  CardStatus = "archived"
)

type Card struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  CardVisibility `json:"visibility"`
	Status      CardStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	CardID    string    `json:"card_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Card) CanTransition(to CardStatus) bool {
	switch c.Status {
	case CardDraft:
		return to == CardPublished || to == CardArchived
	case CardPublished:
		return to == CardArchived || to == CardDraft
	case CardArchived:
		return to == CardDraft
	default:
		return false
	}
}

func CanViewCard(actor User, card Card, member *Membership) bool {
	if actor.Status != UserActive || card.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if card.CreatorID == actor.ID || card.AssigneeID == actor.ID {
		return true
	}
	switch card.Visibility {
	case VisibilityPublic:
		return card.Status == CardPublished
	case VisibilityWorkspace:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		// Only the creator/assignee (handled above) or a platform admin may see a private card.
		return false
	default:
		return false
	}
}

func CanEditCard(actor User, card Card, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == card.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
