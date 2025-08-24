package auth

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
)

// AdminPortalTemplate is the admin portal HTML template
var AdminPortalTemplate = template.Must(template.New("admin").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Forge Utah - Admin Portal</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;600&display=swap');
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'JetBrains Mono', monospace;
            background: #0a0e0f;
            color: #00ff41;
            min-height: 100vh;
            padding: 20px;
        }
        
        /* Scanlines effect */
        body::before {
            content: "";
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(
                rgba(18, 16, 16, 0) 50%,
                rgba(0, 0, 0, 0.25) 50%
            );
            background-size: 100% 2px;
            z-index: 1;
            pointer-events: none;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
            position: relative;
            z-index: 2;
        }
        
        .header {
            background: linear-gradient(135deg, #0f1419 0%, #1a1f29 100%);
            border: 2px solid #00ff41;
            border-radius: 8px;
            padding: 20px;
            margin-bottom: 30px;
            box-shadow: 0 0 20px rgba(0, 255, 65, 0.3);
        }
        
        .header h1 {
            font-size: 24px;
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .user-info {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-top: 15px;
            padding-top: 15px;
            border-top: 1px solid rgba(0, 255, 65, 0.3);
        }
        
        .user-details {
            font-size: 12px;
            opacity: 0.8;
        }
        
        .logout-btn {
            background: rgba(255, 0, 0, 0.2);
            border: 1px solid #ff3333;
            color: #ff3333;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            text-decoration: none;
            font-size: 12px;
            transition: all 0.3s;
        }
        
        .logout-btn:hover {
            background: rgba(255, 0, 0, 0.3);
            box-shadow: 0 0 10px rgba(255, 51, 51, 0.5);
        }
        
        .panel {
            background: linear-gradient(135deg, #0f1419 0%, #1a1f29 100%);
            border: 1px solid #00ff41;
            border-radius: 8px;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 0 15px rgba(0, 255, 65, 0.2);
        }
        
        .panel h2 {
            font-size: 18px;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 1px solid rgba(0, 255, 65, 0.3);
            text-transform: uppercase;
        }
        
        .search-box {
            width: 100%;
            padding: 10px;
            background: rgba(0, 0, 0, 0.5);
            border: 1px solid #00ff41;
            color: #00ff41;
            border-radius: 4px;
            margin-bottom: 20px;
            font-family: inherit;
        }
        
        .search-box::placeholder {
            color: rgba(0, 255, 65, 0.5);
        }
        
        .user-list {
            max-height: 600px;
            overflow-y: auto;
        }
        
        .user-item {
            background: rgba(0, 0, 0, 0.3);
            border: 1px solid rgba(0, 255, 65, 0.3);
            border-radius: 4px;
            padding: 15px;
            margin-bottom: 10px;
            display: flex;
            justify-content: space-between;
            align-items: center;
            transition: all 0.3s;
        }
        
        .user-item:hover {
            border-color: #00ff41;
            box-shadow: 0 0 10px rgba(0, 255, 65, 0.3);
        }
        
        .user-avatar {
            width: 40px;
            height: 40px;
            border-radius: 50%;
            border: 2px solid #00ff41;
            margin-right: 15px;
        }
        
        .user-main {
            display: flex;
            align-items: center;
            flex: 1;
        }
        
        .user-name {
            font-weight: 600;
            margin-bottom: 5px;
        }
        
        .user-email {
            font-size: 12px;
            opacity: 0.7;
        }
        
        .user-roles {
            display: flex;
            gap: 10px;
            margin-right: 20px;
        }
        
        .role-badge {
            background: rgba(0, 255, 65, 0.2);
            border: 1px solid #00ff41;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 11px;
            text-transform: uppercase;
        }
        
        .role-badge.super_admin {
            background: rgba(255, 0, 0, 0.2);
            border-color: #ff3333;
            color: #ff3333;
        }
        
        .role-badge.admin {
            background: rgba(255, 165, 0, 0.2);
            border-color: #ffa500;
            color: #ffa500;
        }
        
        .role-badge.meetup_organizer {
            background: rgba(0, 123, 255, 0.2);
            border-color: #007bff;
            color: #007bff;
        }
        
        .role-badge.moderator {
            background: rgba(255, 255, 0, 0.2);
            border-color: #ffff00;
            color: #ffff00;
        }
        
        .role-badge.verified {
            background: rgba(0, 255, 0, 0.2);
            border-color: #00ff00;
            color: #00ff00;
        }
        
        .user-actions {
            display: flex;
            gap: 10px;
        }
        
        .action-btn {
            background: rgba(0, 0, 0, 0.5);
            border: 1px solid #00ff41;
            color: #00ff41;
            padding: 6px 12px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 12px;
            transition: all 0.3s;
            font-family: inherit;
        }
        
        .action-btn:hover {
            background: rgba(0, 255, 65, 0.2);
            box-shadow: 0 0 10px rgba(0, 255, 65, 0.3);
        }
        
        .action-btn.danger {
            border-color: #ff3333;
            color: #ff3333;
        }
        
        .action-btn.danger:hover {
            background: rgba(255, 0, 0, 0.2);
            box-shadow: 0 0 10px rgba(255, 51, 51, 0.3);
        }
        
        .modal {
            display: none;
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.8);
            z-index: 1000;
            align-items: center;
            justify-content: center;
        }
        
        .modal.active {
            display: flex;
        }
        
        .modal-content {
            background: linear-gradient(135deg, #0f1419 0%, #1a1f29 100%);
            border: 2px solid #00ff41;
            border-radius: 8px;
            padding: 30px;
            max-width: 500px;
            width: 90%;
            box-shadow: 0 0 40px rgba(0, 255, 65, 0.5);
        }
        
        .modal-header {
            margin-bottom: 20px;
            padding-bottom: 15px;
            border-bottom: 1px solid rgba(0, 255, 65, 0.3);
        }
        
        .modal h3 {
            font-size: 18px;
            text-transform: uppercase;
        }
        
        .role-selector {
            display: grid;
            gap: 10px;
            margin: 20px 0;
        }
        
        .role-option {
            display: flex;
            align-items: center;
            padding: 10px;
            background: rgba(0, 0, 0, 0.3);
            border: 1px solid rgba(0, 255, 65, 0.3);
            border-radius: 4px;
            cursor: pointer;
            transition: all 0.3s;
        }
        
        .role-option:hover {
            border-color: #00ff41;
            background: rgba(0, 255, 65, 0.1);
        }
        
        .role-option input {
            margin-right: 15px;
            width: 18px;
            height: 18px;
            accent-color: #00ff41;
        }
        
        .role-info {
            flex: 1;
        }
        
        .role-name {
            font-weight: 600;
            margin-bottom: 5px;
        }
        
        .role-desc {
            font-size: 11px;
            opacity: 0.7;
        }
        
        .modal-actions {
            display: flex;
            gap: 10px;
            justify-content: flex-end;
            margin-top: 25px;
        }
        
        .loading {
            text-align: center;
            padding: 40px;
            font-size: 14px;
            opacity: 0.7;
        }
        
        .error {
            background: rgba(255, 0, 0, 0.1);
            border: 1px solid #ff3333;
            color: #ff3333;
            padding: 15px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        
        .success {
            background: rgba(0, 255, 65, 0.1);
            border: 1px solid #00ff41;
            color: #00ff41;
            padding: 15px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
        
        @keyframes spin {
            from { transform: rotate(0deg); }
            to { transform: rotate(360deg); }
        }
        
        .loading-dots {
            animation: pulse 1.5s infinite;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🛡️ FORGE UTAH ADMIN PORTAL</h1>
            <div class="user-info">
                <div class="user-details">
                    Logged in as: <strong>{{.CurrentUser.Name}}</strong> ({{.CurrentUser.Email}})
                    <br>Role: <span class="role-badge {{.CurrentUserRole}}">{{.CurrentUserRole}}</span>
                </div>
                <a href="/logout" class="logout-btn">LOGOUT</a>
            </div>
        </div>
        
        <div id="alerts"></div>
        
        <div class="panel">
            <h2>User Management</h2>
            <input type="text" class="search-box" id="searchBox" placeholder="Search users by name or email...">
            
            <div class="user-list" id="userList">
                <div class="loading">
                    <span class="loading-dots">Loading users...</span>
                </div>
            </div>
        </div>
    </div>
    
    <!-- Role Management Modal -->
    <div class="modal" id="roleModal">
        <div class="modal-content">
            <div class="modal-header">
                <h3>Manage Roles for <span id="modalUserName"></span></h3>
            </div>
            <div class="role-selector" id="roleSelector">
                <!-- Roles will be populated here -->
            </div>
            <div class="modal-actions">
                <button class="action-btn" onclick="closeModal()">Cancel</button>
                <button class="action-btn" onclick="saveRoles()">Save Changes</button>
            </div>
        </div>
    </div>
    
    <script>
        let users = [];
        let allRoles = [];
        let currentEditUser = null;
        
        // Load initial data with proper timing
        async function init() {
            // Show loading state
            document.getElementById('userList').innerHTML = 
                '<div class="loading" style="text-align: center; padding: 40px; color: #00ff41;">' +
                '<div style="display: inline-block; font-size: 24px; animation: spin 1s linear infinite;">⟳</div>' +
                '<div style="margin-top: 10px;">Loading users...</div>' +
                '</div>';
            
            // Wait a moment for cookies to settle after redirect
            await new Promise(resolve => setTimeout(resolve, 100));
            
            // Check for auth token
            const token = getCookie('auth_token');
            console.log('Checking for auth token:', token ? 'Found' : 'Not found');
            
            if (!token) {
                console.error('No auth token found, redirecting to login...');
                document.getElementById('userList').innerHTML = 
                    '<div class="error" style="color: #ff3333; padding: 20px;">' +
                    'Authentication required. Redirecting to login...' +
                    '</div>';
                setTimeout(() => {
                    window.location.href = '/login?app_id=admin&app_name=Admin%20Portal&redirect_uri=/admin&login_type=web';
                }, 1500);
                return;
            }
            
            try {
                await loadUsers();
                await loadRoles();
                setupSearch();
            } catch (error) {
                console.error('Failed to initialize:', error);
                document.getElementById('userList').innerHTML = 
                    '<div class="error" style="color: #ff3333; padding: 20px;">' +
                    'Failed to load data. Please refresh the page or try logging in again.' +
                    '</div>';
            }
        }
        
        async function loadUsers() {
            try {
                const token = getCookie('auth_token');
                console.log('Token from cookie:', token ? 'Found' : 'Not found');
                
                if (!token) {
                    throw new Error('No authentication token found');
                }
                
                const response = await fetch('/admin/api/users', {
                    method: 'GET',
                    credentials: 'same-origin',
                    headers: {
                        'Authorization': 'Bearer ' + token
                    }
                });
                
                if (!response.ok) {
                    console.error('Failed to load users:', response.status, response.statusText);
                    throw new Error('Failed to load users');
                }
                
                users = await response.json();
                renderUsers(users);
            } catch (error) {
                showError('Failed to load users: ' + error.message);
            }
        }
        
        async function loadRoles() {
            try {
                const response = await fetch('/admin/roles', {
                    headers: {
                        'Authorization': 'Bearer ' + getCookie('auth_token')
                    }
                });
                
                if (!response.ok) throw new Error('Failed to load roles');
                
                allRoles = await response.json();
            } catch (error) {
                showError('Failed to load roles: ' + error.message);
            }
        }
        
        function renderUsers(userList) {
            const container = document.getElementById('userList');
            
            if (userList.length === 0) {
                container.innerHTML = '<div class="loading">No users found</div>';
                return;
            }
            
            container.innerHTML = userList.map(user => ` + "`" + `
                <div class="user-item">
                    <div class="user-main">
                        ${user.avatar ? ` + "`" + `<img src="${user.avatar}" alt="${user.name}" class="user-avatar">` + "`" + ` : ''}
                        <div>
                            <div class="user-name">${user.name}</div>
                            <div class="user-email">${user.email}</div>
                        </div>
                    </div>
                    <div class="user-roles">
                        ${(user.roles || []).map(role => ` + "`" + `
                            <span class="role-badge ${role}">${role.replace('_', ' ')}</span>
                        ` + "`" + `).join('')}
                    </div>
                    <div class="user-actions">
                        <button class="action-btn" onclick="editRoles('${user.id}')">Edit Roles</button>
                    </div>
                </div>
            ` + "`" + `).join('');
        }
        
        function setupSearch() {
            const searchBox = document.getElementById('searchBox');
            searchBox.addEventListener('input', (e) => {
                const query = e.target.value.toLowerCase();
                const filtered = users.filter(user => 
                    user.name.toLowerCase().includes(query) ||
                    user.email.toLowerCase().includes(query)
                );
                renderUsers(filtered);
            });
        }
        
        function editRoles(userId) {
            currentEditUser = users.find(u => u.id === userId);
            if (!currentEditUser) return;
            
            document.getElementById('modalUserName').textContent = currentEditUser.name;
            
            const selector = document.getElementById('roleSelector');
            selector.innerHTML = allRoles.map(role => ` + "`" + `
                <label class="role-option">
                    <input type="checkbox" value="${role.id}" 
                        ${(currentEditUser.roles || []).includes(role.id) ? 'checked' : ''}>
                    <div class="role-info">
                        <div class="role-name">${role.name}</div>
                        <div class="role-desc">${role.description}</div>
                    </div>
                </label>
            ` + "`" + `).join('');
            
            document.getElementById('roleModal').classList.add('active');
        }
        
        function closeModal() {
            document.getElementById('roleModal').classList.remove('active');
            currentEditUser = null;
        }
        
        async function saveRoles() {
            if (!currentEditUser) return;
            
            const checkboxes = document.querySelectorAll('#roleSelector input[type="checkbox"]');
            const selectedRoles = Array.from(checkboxes)
                .filter(cb => cb.checked)
                .map(cb => cb.value);
            
            try {
                // Remove old roles
                for (const role of (currentEditUser.roles || [])) {
                    if (!selectedRoles.includes(role)) {
                        await fetch(` + "`" + `/admin/users/${currentEditUser.id}/roles/${role}` + "`" + `, {
                            method: 'DELETE',
                            headers: {
                                'Authorization': 'Bearer ' + getCookie('auth_token')
                            }
                        });
                    }
                }
                
                // Add new roles
                for (const role of selectedRoles) {
                    if (!(currentEditUser.roles || []).includes(role)) {
                        await fetch(` + "`" + `/admin/users/${currentEditUser.id}/roles` + "`" + `, {
                            method: 'POST',
                            headers: {
                                'Authorization': 'Bearer ' + getCookie('auth_token'),
                                'Content-Type': 'application/json'
                            },
                            body: JSON.stringify({ role_id: role })
                        });
                    }
                }
                
                showSuccess('Roles updated successfully');
                closeModal();
                await loadUsers();
            } catch (error) {
                showError('Failed to update roles: ' + error.message);
            }
        }
        
        function showError(message) {
            const alerts = document.getElementById('alerts');
            alerts.innerHTML = ` + "`" + `<div class="error">${message}</div>` + "`" + `;
            setTimeout(() => alerts.innerHTML = '', 5000);
        }
        
        function showSuccess(message) {
            const alerts = document.getElementById('alerts');
            alerts.innerHTML = ` + "`" + `<div class="success">${message}</div>` + "`" + `;
            setTimeout(() => alerts.innerHTML = '', 5000);
        }
        
        function getCookie(name) {
            console.log('All cookies:', document.cookie);
            const value = ` + "`" + `; ${document.cookie}` + "`" + `;
            const parts = value.split(` + "`" + `; ${name}=` + "`" + `);
            if (parts.length === 2) {
                const cookieValue = parts.pop().split(';').shift();
                console.log('Found cookie', name, ':', cookieValue ? 'exists' : 'empty');
                return cookieValue;
            }
            console.log('Cookie', name, 'not found');
            return null;
        }
        
        // Close modal on escape key
        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') closeModal();
        });
        
        // Close modal on outside click
        document.getElementById('roleModal').addEventListener('click', (e) => {
            if (e.target.id === 'roleModal') closeModal();
        });
        
        // Initialize on load
        init();
    </script>
</body>
</html>
`))

// AdminHandlers provides handlers for the admin portal
type AdminHandlers struct {
	rbacService *RBACService
	jwtService  *JWTService
	config      *Config
	userStore   map[string]*User // Simple in-memory user store
}

// NewAdminHandlers creates new admin handlers
func NewAdminHandlers(rbacService *RBACService, jwtService *JWTService, config *Config) *AdminHandlers {
	return &AdminHandlers{
		rbacService: rbacService,
		jwtService:  jwtService,
		config:      config,
		userStore:   make(map[string]*User),
	}
}

// HandleAdminPortal serves the admin portal page
func (h *AdminHandlers) HandleAdminPortal(w http.ResponseWriter, r *http.Request) {
	// Check if token is provided in URL (from OAuth callback)
	tokenParam := r.URL.Query().Get("token")
	if tokenParam != "" {
		// Validate the token first
		authToken, err := h.jwtService.ValidateToken(tokenParam)
		if err != nil {
			log.Printf("Invalid token provided in URL: %v", err)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		
		// Store the user in our userStore if not already there
		if _, exists := h.userStore[authToken.UserID]; !exists {
			log.Printf("Storing user %s in userStore", authToken.UserID)
			h.userStore[authToken.UserID] = &User{
				ID:          authToken.UserID,
				Email:       authToken.Email,
				Name:        authToken.Email, // Use email as name if not available
				SlackID:     authToken.SlackID,
				WorkspaceID: authToken.WorkspaceID,
			}
		}
		
		// Set cookie with the valid token
		isHTTPS := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		log.Printf("Setting auth_token cookie, HTTPS: %v", isHTTPS)
		http.SetCookie(w, &http.Cookie{
			Name:     "auth_token",
			Value:    tokenParam,
			Path:     "/",
			HttpOnly: false, // Allow JavaScript to read the cookie
			Secure:   isHTTPS, // Set based on connection type
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400 * 7, // 7 days
		})
		
		// Redirect to clean URL without token parameter
		log.Printf("Redirecting to /admin after setting cookie")
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}
	
	// Check authentication from cookie
	cookie, err := r.Cookie("auth_token")
	if err != nil {
		// Redirect to login with web login type
		http.Redirect(w, r, fmt.Sprintf("/login?app_id=admin&app_name=Admin%%20Portal&redirect_uri=/admin&login_type=web"), http.StatusFound)
		return
	}
	
	// Validate token from cookie
	authToken, err := h.jwtService.ValidateToken(cookie.Value)
	if err != nil {
		// Clear invalid cookie and redirect to login
		http.SetCookie(w, &http.Cookie{
			Name:   "auth_token",
			Path:   "/",
			MaxAge: -1,
		})
		http.Redirect(w, r, fmt.Sprintf("/login?app_id=admin&app_name=Admin%%20Portal&redirect_uri=/admin&login_type=web"), http.StatusFound)
		return
	}
	
	// Check admin permission
	hasPermission, _ := h.rbacService.CheckPermission(authToken.UserID, "users", "write")
	if !hasPermission {
		http.Error(w, "Access Denied - Admin privileges required", http.StatusForbidden)
		return
	}
	
	// Get current user
	currentUser, exists := h.userStore[authToken.UserID]
	if !exists {
		currentUser = &User{
			ID:    authToken.UserID,
			Email: authToken.Email,
			Name:  "Admin User",
		}
	}
	
	// Get user's primary role for display
	roles, _ := h.rbacService.GetUserRoles(authToken.UserID)
	primaryRole := "viewer"
	if len(roles) > 0 {
		// Get the highest role
		for _, role := range roles {
			if role.ID == "super_admin" {
				primaryRole = "super_admin"
				break
			} else if role.ID == "admin" && primaryRole != "super_admin" {
				primaryRole = "admin"
			} else if primaryRole == "viewer" {
				primaryRole = role.ID
			}
		}
	}
	
	// Render the admin portal
	data := struct {
		CurrentUser     *User
		CurrentUserRole string
	}{
		CurrentUser:     currentUser,
		CurrentUserRole: primaryRole,
	}
	
	w.Header().Set("Content-Type", "text/html")
	AdminPortalTemplate.Execute(w, data)
}

// HandleAdminCallback handles the OAuth callback for admin portal
func (h *AdminHandlers) HandleAdminCallback(w http.ResponseWriter, r *http.Request) {
	// Get token from query params (sent by auth server redirect)
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "No token provided", http.StatusBadRequest)
		return
	}
	
	// Validate token
	authToken, err := h.jwtService.ValidateToken(token)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}
	
	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400, // 24 hours
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	
	// Store user info
	h.userStore[authToken.UserID] = &User{
		ID:          authToken.UserID,
		Email:       authToken.Email,
		Name:        authToken.Email, // Use email as name if not available
		SlackID:     authToken.SlackID,
		WorkspaceID: authToken.WorkspaceID,
	}
	
	// Redirect to admin portal
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// HandleGetAllUsers returns all users with their roles
func (h *AdminHandlers) HandleGetAllUsers(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		// Try cookie
		cookie, err := r.Cookie("auth_token")
		if err != nil {
			log.Printf("No auth token in cookie: %v", err)
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		authHeader = "Bearer " + cookie.Value
		log.Printf("Using token from cookie")
	} else {
		log.Printf("Using token from Authorization header")
	}
	
	// Extract token
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		log.Printf("Invalid authorization header format: %s", authHeader)
		http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
		return
	}
	
	// Validate token
	authToken, err := h.jwtService.ValidateToken(parts[1])
	if err != nil {
		log.Printf("Token validation failed: %v", err)
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}
	log.Printf("Token validated for user: %s", authToken.UserID)
	
	// Check permission
	hasPermission, _ := h.rbacService.CheckPermission(authToken.UserID, "users", "read")
	if !hasPermission {
		http.Error(w, "Permission denied", http.StatusForbidden)
		return
	}
	
	// Get all users from store
	users := make([]map[string]interface{}, 0)
	for _, user := range h.userStore {
		roles, _ := h.rbacService.GetUserRoles(user.ID)
		roleIDs := make([]string, len(roles))
		for i, role := range roles {
			roleIDs[i] = role.ID
		}
		
		users = append(users, map[string]interface{}{
			"id":     user.ID,
			"email":  user.Email,
			"name":   user.Name,
			"avatar": user.Avatar,
			"roles":  roleIDs,
		})
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// StoreUser stores a user in the admin handler's user store
func (h *AdminHandlers) StoreUser(user *User) {
	h.userStore[user.ID] = user
}

// HandleLogout logs out the user
func (h *AdminHandlers) HandleLogout(w http.ResponseWriter, r *http.Request) {
	// Clear the auth cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	
	// Redirect to login
	http.Redirect(w, r, "/", http.StatusFound)
}