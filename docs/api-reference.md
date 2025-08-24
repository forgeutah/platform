# Forge Platform API Reference

## Base URL

```
Production: https://auth.forge.utah
Development: http://localhost:3000
```

## Authentication

Most endpoints require a Bearer token in the Authorization header:

```http
Authorization: Bearer <jwt-token>
```

## Endpoints

### Authentication

#### GET /login

Display the authentication portal page.

**Query Parameters:**
- `app_id` (string, optional) - Application identifier
- `app_name` (string, optional) - Display name for the application
- `callback` (string, optional) - URL to POST tokens to after authentication
- `redirect_uri` (string, optional) - URL to redirect browser to after authentication

**Example:**
```
GET /login?app_id=forge-web&app_name=Forge%20Portal&callback=https://portal.forge.utah/auth
```

---

#### GET /auth/start

Get OAuth authorization URL for API-based flows.

**Response:**
```json
{
  "auth_url": "https://slack.com/oauth/v2/authorize?...",
  "state": "random-state-string"
}
```

---

#### POST /auth/exchange

Exchange temporary code for JWT tokens.

**Request Body:**
```json
{
  "code": "temporary-auth-code"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "user_abc123",
    "email": "user@forge.utah",
    "name": "John Doe",
    "slack_id": "U0123456789",
    "workspace_id": "TC92KEFJT"
  },
  "expires_at": "2024-01-01T12:00:00Z"
}
```

---

### Authorization

#### POST /auth/check

Check if a user has permission to perform an action.

**Request Body:**
```json
{
  "token": "jwt-token",
  "resource": "meetups",
  "action": "create"
}
```

**Alternative with user_id:**
```json
{
  "user_id": "user_abc123",
  "resource": "meetups",
  "action": "create"
}
```

**Response:**
```json
{
  "allowed": true,
  "reason": "Permission granted"
}
```

**Error Response:**
```json
{
  "allowed": false,
  "reason": "Permission denied"
}
```

---

#### GET /auth/roles

Get the current user's roles.

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Response:**
```json
{
  "user_id": "user_abc123",
  "roles": [
    {
      "id": "verified",
      "name": "Verified Member",
      "description": "Verified members can participate in discussions and RSVP to events",
      "permissions": ["content:read", "content:write", "meetups:rsvp"],
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

#### GET /auth/permissions

Get the current user's permissions.

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Response:**
```json
{
  "user_id": "user_abc123",
  "permissions": [
    "content:read",
    "content:write",
    "meetups:read",
    "meetups:rsvp",
    "projects:read",
    "users:read"
  ]
}
```

---

### Admin Endpoints

All admin endpoints require appropriate permissions.

#### GET /admin/roles

List all available roles in the system.

**Required Permission:** `users:read`

**Response:**
```json
[
  {
    "id": "viewer",
    "name": "Viewer",
    "description": "Basic read-only access to public content",
    "permissions": ["content:read", "meetups:read", "projects:read"],
    "created_at": "2024-01-01T00:00:00Z"
  },
  {
    "id": "verified",
    "name": "Verified Member",
    "description": "Verified members can participate in discussions and RSVP to events",
    "permissions": ["content:read", "content:write", "meetups:read", "meetups:rsvp"],
    "created_at": "2024-01-01T00:00:00Z"
  }
  // ... more roles
]
```

---

#### GET /admin/permissions

List all available permissions in the system.

**Required Permission:** `users:read`

**Response:**
```json
[
  {
    "id": "content:read",
    "name": "View Content",
    "resource": "content",
    "action": "read",
    "description": "View public content and discussions"
  },
  {
    "id": "content:write",
    "name": "Create Content",
    "resource": "content",
    "action": "write",
    "description": "Create posts, comments, and discussions"
  }
  // ... more permissions
]
```

---

#### GET /admin/users/{user_id}/roles

Get roles assigned to a specific user.

**Required Permission:** `users:read`

**Path Parameters:**
- `user_id` - The user's ID

**Response:**
```json
{
  "user_id": "user_abc123",
  "roles": [
    {
      "id": "verified",
      "name": "Verified Member",
      "description": "Verified members can participate in discussions and RSVP to events",
      "permissions": ["content:read", "content:write", "meetups:rsvp"],
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

#### POST /admin/users/{user_id}/roles

Assign a role to a user.

**Required Permission:** `users:write`

**Path Parameters:**
- `user_id` - The user's ID

**Request Body:**
```json
{
  "role_id": "meetup_organizer"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Role assigned successfully"
}
```

---

#### DELETE /admin/users/{user_id}/roles/{role_id}

Remove a role from a user.

**Required Permission:** `users:write`

**Path Parameters:**
- `user_id` - The user's ID
- `role_id` - The role ID to remove

**Response:**
```json
{
  "status": "success",
  "message": "Role removed successfully"
}
```

---

### Health Check

#### GET /health

Check if the service is running.

**Response:**
```json
{
  "status": "healthy",
  "service": "forge-auth-server"
}
```

---

## Error Responses

All endpoints may return standard HTTP error codes:

### 400 Bad Request
```json
{
  "error": "Invalid request",
  "message": "Missing required parameter: resource"
}
```

### 401 Unauthorized
```json
{
  "error": "Authentication required",
  "message": "Invalid or expired token"
}
```

### 403 Forbidden
```json
{
  "error": "Permission denied",
  "message": "Admin access required"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error",
  "message": "An unexpected error occurred"
}
```

## Rate Limiting

Currently, no rate limiting is implemented. In production, consider adding:
- 100 requests per minute for authentication endpoints
- 1000 requests per minute for authorization checks
- 10 requests per minute for admin operations

## Webhooks

The auth server can POST to callback URLs when configured:

### Authentication Callback

When a `callback` URL is provided during login, the server will POST:

```json
{
  "code": "temporary-auth-code",
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "user_abc123",
    "email": "user@forge.utah",
    "name": "John Doe",
    "slack_id": "U0123456789",
    "workspace_id": "TC92KEFJT"
  },
  "expires_at": "2024-01-01T12:00:00Z"
}
```

The callback endpoint should respond with:
- `200 OK` - Authentication data received successfully
- Any other status code will be logged but not retried

## SDK Examples

### JavaScript/TypeScript

```typescript
class ForgeAuthClient {
  constructor(private baseUrl: string) {}
  
  async checkPermission(token: string, resource: string, action: string): Promise<boolean> {
    const response = await fetch(`${this.baseUrl}/auth/check`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token, resource, action })
    });
    
    const data = await response.json();
    return data.allowed;
  }
  
  async getUserRoles(token: string): Promise<Role[]> {
    const response = await fetch(`${this.baseUrl}/auth/roles`, {
      headers: { 'Authorization': `Bearer ${token}` }
    });
    
    const data = await response.json();
    return data.roles;
  }
}
```

### Go

```go
package forgeauth

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Client struct {
    BaseURL string
}

func (c *Client) CheckPermission(token, resource, action string) (bool, error) {
    body, _ := json.Marshal(map[string]string{
        "token":    token,
        "resource": resource,
        "action":   action,
    })
    
    resp, err := http.Post(
        c.BaseURL + "/auth/check",
        "application/json",
        bytes.NewReader(body),
    )
    if err != nil {
        return false, err
    }
    defer resp.Body.Close()
    
    var result struct {
        Allowed bool `json:"allowed"`
    }
    json.NewDecoder(resp.Body).Decode(&result)
    
    return result.Allowed, nil
}
```

### Python

```python
import requests

class ForgeAuthClient:
    def __init__(self, base_url):
        self.base_url = base_url
    
    def check_permission(self, token, resource, action):
        response = requests.post(
            f"{self.base_url}/auth/check",
            json={
                "token": token,
                "resource": resource,
                "action": action
            }
        )
        return response.json()["allowed"]
    
    def get_user_roles(self, token):
        response = requests.get(
            f"{self.base_url}/auth/roles",
            headers={"Authorization": f"Bearer {token}"}
        )
        return response.json()["roles"]
```