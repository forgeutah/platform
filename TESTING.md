# Testing Setup Checklist

## Prerequisites
✅ ngrok running on https://cb.ngrok.app pointing to port 8011

## Slack App Configuration

1. **Go to your Slack App** at [api.slack.com/apps](https://api.slack.com/apps)

2. **OAuth & Permissions**:
   - Add Redirect URL: `https://cb.ngrok.app/callback`
   - OAuth Scopes needed:
     - `users:read`
     - `users:read.email`
     - `team:read` (optional)

3. **Get Credentials** from "Basic Information":
   - Copy Client ID
   - Copy Client Secret

## Local Setup

1. **Update `.env` file**:
   ```bash
   # Edit .env and add your Slack credentials:
   SLACK_CLIENT_ID=your_actual_client_id
   SLACK_CLIENT_SECRET=your_actual_client_secret
   ```

2. **Install Go dependencies**:
   ```bash
   make deps
   ```

## Running the Test

### Terminal 1 - Auth Server:
```bash
make auth-server
```
Should output:
- 🚀 Auth server starting on port 8011
- 📝 Configure Slack OAuth redirect URL to: https://cb.ngrok.app/callback

### Terminal 2 - Test TUI:
```bash
make test-tui
```

Then:
1. Choose option "1" for automatic login
2. Browser should open to Slack
3. Authorize the app
4. You'll see either:
   - ✅ Automatic callback to TUI (best case)
   - 📋 A code to copy and paste (fallback)

## Troubleshooting

### "redirect_uri_mismatch" error
- Make sure `https://cb.ngrok.app/callback` is in Slack OAuth settings
- No trailing slash!
- Must be HTTPS

### "invalid_client_id" error
- Double-check your SLACK_CLIENT_ID in .env
- Make sure there are no extra spaces

### Connection refused
- Verify ngrok is running: `ngrok http --url=cb.ngrok.app 8011`
- Check auth server is on port 8011
- Confirm AUTH_SERVER_URL=https://cb.ngrok.app in .env

### Browser doesn't open
- The URL will be printed - copy and paste it manually

## What Success Looks Like

After successful authentication, you should see:
```
✅ Authentication successful!
=====================================
👤 User: Your Name
📧 Email: you@example.com
🏢 Slack ID: U123456
🏭 Workspace: T123456
⏰ Expires: 2024-01-01 12:00:00

📋 Access Token:
[JWT token here]

📋 Refresh Token:
[Refresh token here]
```

Save these tokens to test the validation and refresh features!