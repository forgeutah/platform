package auth

import (
	"fmt"
	"time"

	"github.com/slack-go/slack"
	"golang.org/x/oauth2"
)

// getUserFromOAuthResponse extracts user info from the OAuth token response
func (s *OAuthServer) getUserFromOAuthResponse(token *oauth2.Token) (*User, error) {
	// Slack OAuth v2 returns user info in Extra fields
	extra := token.Extra("authed_user")
	if extra == nil {
		return nil, fmt.Errorf("no authed_user in token response")
	}
	
	// Convert to map
	authedUser, ok := extra.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid authed_user format")
	}
	
	// Extract user ID from the authed_user
	userID, ok := authedUser["id"].(string)
	if !ok || userID == "" {
		return nil, fmt.Errorf("no user ID in authed_user")
	}
	
	// Also get team info from token extras
	teamID := ""
	if team := token.Extra("team"); team != nil {
		if teamMap, ok := team.(map[string]interface{}); ok {
			if id, ok := teamMap["id"].(string); ok {
				teamID = id
			}
		}
	}
	
	// Now use the user ID to get full user info
	// The token.AccessToken might be a bot token, but we need the actual user info
	api := slack.New(token.AccessToken)
	
	// Get detailed user info using the user ID from oauth response
	userInfo, err := api.GetUserInfo(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info for %s: %w", userID, err)
	}
	
	user := &User{
		ID:          generateID(),
		Email:       userInfo.Profile.Email,
		Name:        userInfo.Profile.RealName,
		SlackID:     userID,  // Use the authed_user ID, not bot ID
		WorkspaceID: teamID,
		Avatar:      userInfo.Profile.Image192,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	// If name is empty, use display name
	if user.Name == "" {
		user.Name = userInfo.Profile.DisplayName
	}
	
	return user, nil
}

// getUserFromSlack fetches user information from Slack API (fallback method)
func (s *OAuthServer) getUserFromSlack(accessToken string) (*User, error) {
	api := slack.New(accessToken)
	
	// Get authenticated user info
	authTest, err := api.AuthTest()
	if err != nil {
		return nil, fmt.Errorf("auth test failed: %w", err)
	}
	
	// Get detailed user info
	userInfo, err := api.GetUserInfo(authTest.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	
	// Get team info for workspace ID
	teamInfo, err := api.GetTeamInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get team info: %w", err)
	}
	
	user := &User{
		ID:          generateID(),
		Email:       userInfo.Profile.Email,
		Name:        userInfo.Profile.RealName,
		SlackID:     userInfo.ID,
		WorkspaceID: teamInfo.ID,
		Avatar:      userInfo.Profile.Image192,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	// If name is empty, use display name
	if user.Name == "" {
		user.Name = userInfo.Profile.DisplayName
	}
	
	return user, nil
}

// generateID generates a unique ID for the user
func generateID() string {
	// Simple ID generation - in production, use a proper UUID library
	return fmt.Sprintf("user_%s", generateRandomString(16))
}