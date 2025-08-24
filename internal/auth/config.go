package auth

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Slack SlackConfig
	JWT   JWTConfig
	Server ServerConfig
	Casbin CasbinConfig
}

type SlackConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
	TeamID       string // Optional: specify a Slack workspace/team ID
}

type JWTConfig struct {
	Secret      string
	ExpiryHours int
}

type ServerConfig struct {
	AuthPort string
	APIPort  string
}

type CasbinConfig struct {
	ModelPath  string
	PolicyPath string
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	return &Config{
		Slack: SlackConfig{
			ClientID:     viper.GetString("SLACK_CLIENT_ID"),
			ClientSecret: viper.GetString("SLACK_CLIENT_SECRET"),
			RedirectURI:  viper.GetString("SLACK_REDIRECT_URI"),
			Scopes:       []string{"users:read", "users:read.email", "team:read"},
			TeamID:       viper.GetString("SLACK_TEAM_ID"),
		},
		JWT: JWTConfig{
			Secret:      viper.GetString("JWT_SECRET"),
			ExpiryHours: viper.GetInt("JWT_EXPIRY_HOURS"),
		},
		Server: ServerConfig{
			AuthPort: viper.GetString("AUTH_SERVER_PORT"),
			APIPort:  viper.GetString("API_SERVER_PORT"),
		},
		Casbin: CasbinConfig{
			ModelPath:  viper.GetString("CASBIN_MODEL_PATH"),
			PolicyPath: viper.GetString("CASBIN_POLICY_PATH"),
		},
	}, nil
}

func (c *JWTConfig) GetExpiry() time.Duration {
	return time.Duration(c.ExpiryHours) * time.Hour
}