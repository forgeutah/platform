package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/forgeutah/forge-platform/internal/auth"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║     FORGE UTAH FOUNDATION                ║")
	fmt.Println("║     Authentication Test Client            ║")
	fmt.Println("╚══════════════════════════════════════════╝\n")
	
	// Load config
	config, err := auth.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	
	// Get auth server URL
	authServerURL := os.Getenv("AUTH_SERVER_URL")
	if authServerURL == "" {
		authServerURL = "http://localhost:3000"
	}
	
	fmt.Printf("Using auth server: %s\n\n", authServerURL)
	
	// Create TUI auth client
	client := auth.NewTUIAuthClient(config, authServerURL)
	
	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Println("\n┌─ AUTHENTICATION MENU ────────────────────┐")
		fmt.Println("│ 1. Login via Forge Portal (automatic)    │")
		fmt.Println("│ 2. Enter auth code manually              │")
		fmt.Println("│ 3. Validate JWT token                    │")
		fmt.Println("│ 4. Refresh token                         │")
		fmt.Println("│ 5. Exit                                  │")
		fmt.Println("└──────────────────────────────────────────┘")
		fmt.Print("\n> ")
		
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		
		switch choice {
		case "1":
			handleAutoLogin(client)
		case "2":
			handleManualCode(client, reader)
		case "3":
			handleValidateToken(config, reader)
		case "4":
			handleRefreshToken(config, reader)
		case "5":
			fmt.Println("👋 Goodbye!")
			os.Exit(0)
		default:
			fmt.Println("❌ Invalid choice")
		}
	}
}

func handleAutoLogin(client *auth.TUIAuthClient) {
	fmt.Println("\n🚀 Starting authentication flow...")
	
	response, err := client.Authenticate()
	if err != nil {
		fmt.Printf("❌ Authentication failed: %v\n", err)
		fmt.Println("\nIf automatic detection failed, try option 2 to enter the code manually.")
		return
	}
	
	displayAuthSuccess(response)
}

func handleManualCode(client *auth.TUIAuthClient, reader *bufio.Reader) {
	fmt.Print("\nEnter the authentication code: ")
	code, _ := reader.ReadString('\n')
	code = strings.TrimSpace(code)
	
	if code == "" {
		fmt.Println("❌ No code entered")
		return
	}
	
	fmt.Println("🔄 Exchanging code...")
	
	response, err := client.AuthenticateWithCode(code)
	if err != nil {
		fmt.Printf("❌ Failed to authenticate: %v\n", err)
		return
	}
	
	displayAuthSuccess(response)
}

func handleValidateToken(config *auth.Config, reader *bufio.Reader) {
	fmt.Print("\nEnter JWT token: ")
	token, _ := reader.ReadString('\n')
	token = strings.TrimSpace(token)
	
	if token == "" {
		fmt.Println("❌ No token entered")
		return
	}
	
	jwtService := auth.NewJWTService(config)
	authToken, err := jwtService.ValidateToken(token)
	if err != nil {
		fmt.Printf("❌ Invalid token: %v\n", err)
		return
	}
	
	fmt.Println("\n✅ Token is valid!")
	fmt.Printf("User ID: %s\n", authToken.UserID)
	fmt.Printf("Email: %s\n", authToken.Email)
	fmt.Printf("Slack ID: %s\n", authToken.SlackID)
	fmt.Printf("Workspace ID: %s\n", authToken.WorkspaceID)
}

func handleRefreshToken(config *auth.Config, reader *bufio.Reader) {
	fmt.Print("\nEnter refresh token: ")
	refreshToken, _ := reader.ReadString('\n')
	refreshToken = strings.TrimSpace(refreshToken)
	
	if refreshToken == "" {
		fmt.Println("❌ No token entered")
		return
	}
	
	jwtService := auth.NewJWTService(config)
	newToken, newRefresh, err := jwtService.RefreshToken(refreshToken)
	if err != nil {
		fmt.Printf("❌ Failed to refresh: %v\n", err)
		return
	}
	
	fmt.Println("\n✅ Token refreshed successfully!")
	fmt.Println("\n📋 New Access Token:")
	fmt.Println(newToken)
	fmt.Println("\n📋 New Refresh Token:")
	fmt.Println(newRefresh)
}

func displayAuthSuccess(response *auth.AuthResponse) {
	fmt.Println("\n✅ Authentication successful!")
	fmt.Println("=====================================")
	fmt.Printf("👤 User: %s\n", response.User.Name)
	fmt.Printf("📧 Email: %s\n", response.User.Email)
	fmt.Printf("🏢 Slack ID: %s\n", response.User.SlackID)
	fmt.Printf("🏭 Workspace: %s\n", response.User.WorkspaceID)
	fmt.Printf("⏰ Expires: %s\n", response.ExpiresAt.Format("2006-01-02 15:04:05"))
	fmt.Println("\n📋 Access Token:")
	fmt.Println(response.Token)
	fmt.Println("\n📋 Refresh Token:")
	fmt.Println(response.RefreshToken)
	fmt.Println("\n💡 Save these tokens for future API calls!")
}