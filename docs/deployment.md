# Deployment Guide

## Overview

The Forge Platform authentication system consists of:
1. **Auth Server** - Hosted web service that handles Slack OAuth
2. **TUI Clients** - Terminal applications that authenticate through the auth server

## Auth Server Deployment

### Option 1: Deploy to Railway

1. Install Railway CLI:
```bash
npm install -g @railway/cli
```

2. Login and initialize:
```bash
railway login
railway init
```

3. Set environment variables:
```bash
railway variables set SLACK_CLIENT_ID=your_client_id
railway variables set SLACK_CLIENT_SECRET=your_client_secret
railway variables set JWT_SECRET=your-secret-key
railway variables set SERVER_URL=https://your-app.railway.app
```

4. Deploy:
```bash
railway up
```

### Option 2: Deploy to Heroku

1. Create `Procfile`:
```
web: ./auth-server
```

2. Deploy:
```bash
heroku create your-forge-auth
heroku config:set SLACK_CLIENT_ID=your_client_id
heroku config:set SLACK_CLIENT_SECRET=your_client_secret
heroku config:set JWT_SECRET=your-secret-key
heroku config:set SERVER_URL=https://your-forge-auth.herokuapp.com
git push heroku main
```

### Option 3: Deploy to Fly.io

1. Install Fly CLI and login:
```bash
brew install flyctl
fly auth login
```

2. Create `fly.toml`:
```toml
app = "forge-auth"

[build]
  dockerfile = "Dockerfile.auth"

[env]
  PORT = "3000"

[[services]]
  internal_port = 3000
  protocol = "tcp"

  [[services.ports]]
    handlers = ["http"]
    port = 80

  [[services.ports]]
    handlers = ["tls", "http"]
    port = 443
```

3. Deploy:
```bash
fly launch
fly secrets set SLACK_CLIENT_ID=your_client_id
fly secrets set SLACK_CLIENT_SECRET=your_client_secret
fly secrets set JWT_SECRET=your-secret-key
fly deploy
```

## Slack App Configuration

1. Go to [api.slack.com/apps](https://api.slack.com/apps)
2. Select your app
3. Go to "OAuth & Permissions"
4. Update the Redirect URL to:
   ```
   https://your-deployed-server.com/callback
   ```

## Testing the Deployment

### 1. Test Auth Server Health

```bash
curl https://your-server.com/health
```

Expected response:
```json
{
  "status": "healthy",
  "service": "forge-auth-server"
}
```

### 2. Test with TUI Client

Create `.env` file in your TUI application:
```env
AUTH_SERVER_URL=https://your-server.com
JWT_SECRET=same-secret-as-server
```

Run test client:
```bash
make test-tui
```

## Security Checklist

- [ ] Use HTTPS in production (automatic with Railway/Heroku/Fly)
- [ ] Set strong JWT_SECRET (minimum 32 characters)
- [ ] Keep Slack Client Secret secure
- [ ] Enable rate limiting (consider adding middleware)
- [ ] Set up monitoring and logging
- [ ] Regularly rotate secrets
- [ ] Review Slack OAuth scopes (use minimum required)

## Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `SLACK_CLIENT_ID` | Slack OAuth App Client ID | Yes |
| `SLACK_CLIENT_SECRET` | Slack OAuth App Client Secret | Yes |
| `JWT_SECRET` | Secret key for JWT signing | Yes |
| `SERVER_URL` | Public URL of auth server | Yes |
| `PORT` | Server port (default: 3000) | No |
| `CASBIN_MODEL_PATH` | Path to Casbin model | No |
| `CASBIN_POLICY_PATH` | Path to Casbin policies | No |

## Monitoring

### Logs

**Railway:**
```bash
railway logs
```

**Heroku:**
```bash
heroku logs --tail
```

**Fly.io:**
```bash
fly logs
```

### Health Checks

Add monitoring for:
- `/health` endpoint
- OAuth callback success rate
- Token generation metrics
- Code exchange success rate

## Troubleshooting

### "Invalid redirect_uri" error
- Ensure Slack app redirect URL matches exactly
- Include protocol (https://)
- No trailing slashes

### "Connection refused" on TUI
- Check AUTH_SERVER_URL in .env
- Verify server is running
- Check firewall/network settings

### "Invalid token" errors
- Ensure JWT_SECRET matches on server and client
- Check token expiration
- Verify system clocks are synchronized

## Production Considerations

1. **Database**: Consider adding persistent storage for:
   - User sessions
   - Refresh tokens
   - Audit logs

2. **Caching**: Add Redis for:
   - OAuth state management
   - Session storage
   - Rate limiting

3. **Scaling**: 
   - Auth server is stateless (except in-memory codes)
   - Can run multiple instances with sticky sessions
   - Consider using database for code storage

4. **Backup Auth Methods**:
   - API keys for service accounts
   - Emergency access tokens
   - Admin override capabilities