package routes

import (
	"fgmi-backend/internal/handlers"
	"fgmi-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	membershipService := services.NewMembershipService()
	membershipHandler := handlers.NewMembershipHandler(membershipService)

	router.POST("/memberships/register", membershipHandler.CreateMembership)
}
