package handlers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireConfirmation(c *gin.Context, target string) error {
	confirmed := strings.EqualFold(c.GetHeader("X-MCM-Confirm"), "true") ||
		strings.EqualFold(c.Query("confirm"), "true")
	if !confirmed {
		return fmt.Errorf("confirmation required for %s", target)
	}
	return nil
}
