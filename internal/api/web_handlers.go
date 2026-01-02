package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleIndex handles the main index page
func (s *Server) handleIndex(c *gin.Context) {
	// Check if user is logged in
	cookie, err := c.Cookie("token")
	if err != nil || cookie == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Validate token
	_, err = s.authService.ValidateToken(cookie)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.Redirect(http.StatusFound, "/dashboard")
}

// handleLoginPage renders the login page
func (s *Server) handleLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Connext - Login",
	})
}

// handleDashboard renders the dashboard page
func (s *Server) handleDashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title": "Connext - Dashboard",
	})
}

// handleTerminalPage renders the terminal page
func (s *Server) handleTerminalPage(c *gin.Context) {
	sessionID := c.Param("id")
	c.HTML(http.StatusOK, "terminal.html", gin.H{
		"title":     "Connext - Terminal",
		"sessionId": sessionID,
	})
}

// handlePlaybackPage renders the session playback page
func (s *Server) handlePlaybackPage(c *gin.Context) {
	recordingID := c.Param("id")
	c.HTML(http.StatusOK, "playback.html", gin.H{
		"title":       "Connext - Session Playback",
		"recordingId": recordingID,
	})
}
