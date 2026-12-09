package controller

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// GetRankings serves the public model leaderboard. scope=organic is honoured
// only for an administrator, because the organic figure is an internal
// reconciliation view rather than something visitors should compare against
// the published totals.
func GetRankings(c *gin.Context) {
	scope := model.RankingScopeAll
	if c.Query("scope") == "organic" && isAdminRequest(c) {
		scope = model.RankingScopeOrganic
	}

	result, err := service.GetRankingsSnapshot(c.DefaultQuery("period", "week"), scope)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"scope":   scopeName(scope),
		"data":    result,
	})
}

func scopeName(scope model.RankingScope) string {
	if scope == model.RankingScopeOrganic {
		return "organic"
	}
	return "all"
}

// isAdminRequest reports whether the caller is a signed-in administrator. The
// rankings route is public, so this checks the session rather than requiring
// one.
func isAdminRequest(c *gin.Context) bool {
	role, ok := c.Get("role")
	if !ok {
		return false
	}
	value, ok := role.(int)
	return ok && value >= common.RoleAdminUser
}

func GetUserRankings(c *gin.Context) {
	result, err := service.GetUserRankingsSnapshot(c.DefaultQuery("period", "week"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}
