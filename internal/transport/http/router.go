package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry001/internal/application"
	appmw "github.com/wyw14/cry001/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *Handler, tokens application.TokenManager, logger *zap.Logger, timeout time.Duration, origins []string) *gin.Engine {
	r := gin.New()
	r.Use(appmw.RequestID(), appmw.Recover(logger), appmw.Logger(logger), appmw.SecurityHeaders(), appmw.CORS(origins), appmw.Timeout(timeout))
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Readiness)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", h.Register)
		v1.POST("/auth/login", h.Login)
		v1.POST("/auth/refresh", h.Refresh)
		v1.POST("/auth/logout", h.Logout)
	}
	secured := v1.Group("")
	secured.Use(appmw.Auth(tokens))
	{
		secured.POST("/workspaces", h.CreateWorkspace)
		secured.POST("/workspaces/:workspaceID/invitations", h.Invite)
		secured.POST("/invitations/:invitationID/accept", h.AcceptInvitation)
		secured.POST("/workspaces/:workspaceID/transfer", h.TransferOwnership)
		secured.POST("/workspaces/:workspaceID/cards", h.CreateCard)
		secured.GET("/workspaces/:workspaceID/cards", h.SearchCards)
		secured.GET("/workspaces/:workspaceID/activity", h.Activity)
		secured.GET("/workspaces/:workspaceID/stats", h.WorkspaceStats)
		secured.PATCH("/cards/:cardID/status", h.TransitionCard)
		secured.POST("/cards/:cardID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
