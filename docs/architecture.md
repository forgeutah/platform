# Authentication & Authorization Architecture

## Overview

This system implements a secure authentication flow for a TUI admin portal using Slack OAuth 2.0 with a local server callback handler, combined with role-based authorization using Casbin.

## Components

### 1. Authentication Flow

```
TUI Client → Local OAuth Server → Slack OAuth → JWT Generation → TUI Session
```

1. User initiates login in TUI
2. TUI spawns local HTTP server (port 8080)
3. Opens browser to Slack OAuth URL with PKCE
4. User authorizes in Slack
5. Slack redirects to localhost:8080/callback
6. Local server exchanges code for token
7. Fetches user info from Slack
8. Generates JWT with user claims
9. Returns JWT to TUI
10. TUI stores token securely

### 2. Authorization Model

Using **Casbin** for flexible RBAC:

- **Subjects**: Users (identified by email)
- **Objects**: Resources (users, content, profile, etc.)
- **Actions**: Operations (read, write, delete, *)

Example policies:
- `admin` can perform any action on any resource
- `moderator` can read/update users and manage content
- `user` can read/update their own profile

### 3. Token Structure

JWT tokens contain:
```json
{
  "user_id": "uuid",
  "email": "user@example.com",
  "slack_id": "U123456",
  "workspace_id": "W123456",
  "roles": ["admin"],
  "permissions": ["users:*", "content:*"],
  "exp": 1234567890,
  "iat": 1234567890
}
```

## Security Considerations

1. **PKCE (Proof Key for Code Exchange)**: Prevents authorization code interception
2. **State Parameter**: Prevents CSRF attacks
3. **Short-lived Tokens**: JWTs expire after 24 hours
4. **Secure Storage**: Tokens stored in OS keychain (future implementation)
5. **HTTPS Only**: Even for localhost in production
6. **Token Rotation**: Refresh tokens for long-lived sessions

## Data Flow

### Authentication
```
User → TUI → OAuth Server → Slack API → User Profile → JWT Service → TUI
```

### Authorization
```
Request → JWT Validation → Casbin Policy Check → Allow/Deny
```

## Directory Structure

```
forge-platform/
├── cmd/
│   ├── tui/           # TUI client application
│   └── api/           # API server (future)
├── internal/
│   ├── auth/          # Authentication logic
│   │   ├── oauth.go   # OAuth flow implementation
│   │   ├── jwt.go     # JWT generation/validation
│   │   ├── models.go  # Data models
│   │   └── config.go  # Configuration
│   ├── authz/         # Authorization logic
│   │   └── casbin.go  # Casbin integration
│   └── tui/           # TUI components
│       ├── auth.go    # Auth screens
│       └── app.go     # Main TUI app
├── config/
│   ├── auth_model.conf   # Casbin RBAC model
│   └── auth_policy.csv   # Authorization policies
└── pkg/
    └── storage/       # Secure token storage
```

## Libraries

- **golang.org/x/oauth2**: OAuth 2.0 client implementation
- **slack-go/slack**: Official Slack SDK for user profile fetching
- **casbin/casbin**: Authorization library for RBAC
- **golang-jwt/jwt**: JWT token handling
- **charmbracelet/bubbletea**: TUI framework
- **spf13/viper**: Configuration management

## Next Steps

1. Implement OAuth server handler with PKCE
2. Create Slack integration service
3. Build JWT service
4. Integrate Casbin for authorization
5. Create TUI authentication screens
6. Add secure token storage
7. Implement session management