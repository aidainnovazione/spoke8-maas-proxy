package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary configuration file
	configContent := `
log:
  level: "debug"
authentication:
  oauth2:
    enable: true
    issuer: "https://example.com"
    oidcProvider: "https://oidc.example.com"
    loginUrl: "https://example.com/login"
    logoutUrl: "https://example.com/logout"
    oidc: true
    responseType: "code"
    clientId: "test-client-id"
    clientSecret: "test-client-secret"
    redirectUri: "https://example.com/callback"
    skipIntrospection: false
    tokenEndpoint: "https://example.com/token"
    insecureSkipVerify: false
    skipIssuerValidation: false
    scope: "openid profile email"
    strictDiscoveryDocumentValidation: true
    jwksUrl: "https://example.com/jwks"
    usernameClaim: "preferred_username"
    emailClaim: "email"
    groupsClaim: "groups"
`
	tmpFile, err := os.CreateTemp("", "config_test_*.yaml")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(configContent))
	assert.NoError(t, err)
	tmpFile.Close()

	// Set the configuration file path to the temporary file
	os.Args = []string{"cmd", "-conf", tmpFile.Name()}

	// Load the configuration
	err = LoadConfig()
	assert.NoError(t, err)

	// Verify the configuration
	config := GetConfig()
	assert.NotNil(t, config)
	assert.Equal(t, "debug", config.Log.Level)
	assert.True(t, config.Authentication.OAuth2.Enable)
	assert.Equal(t, "https://example.com", config.Authentication.OAuth2.Issuer)
	assert.Equal(t, "https://oidc.example.com", config.Authentication.OAuth2.OidcProvider)
	assert.Equal(t, "https://example.com/login", config.Authentication.OAuth2.LoginUrl)
	assert.Equal(t, "https://example.com/logout", config.Authentication.OAuth2.LogoutUrl)
	assert.True(t, config.Authentication.OAuth2.Oidc)
	assert.Equal(t, "code", config.Authentication.OAuth2.ResponseType)
	assert.Equal(t, "test-client-id", config.Authentication.OAuth2.ClientId)
	assert.Equal(t, "test-client-secret", config.Authentication.OAuth2.ClientSecret)
	assert.Equal(t, "https://example.com/callback", config.Authentication.OAuth2.RedirectUri)
	assert.False(t, config.Authentication.OAuth2.SkipIntrospection)
	assert.Equal(t, "https://example.com/token", config.Authentication.OAuth2.TokenEndpoint)
	assert.False(t, config.Authentication.OAuth2.InsecureSkipVerify)
	assert.False(t, config.Authentication.OAuth2.SkipIssuerValidation)
	assert.Equal(t, "openid profile email", config.Authentication.OAuth2.Scope)
	assert.True(t, config.Authentication.OAuth2.StrictDiscoveryDocumentValidation)
	assert.Equal(t, "https://example.com/jwks", config.Authentication.OAuth2.JwksUrl)
	assert.Equal(t, "preferred_username", config.Authentication.OAuth2.UsernameClaim)
	assert.Equal(t, "email", config.Authentication.OAuth2.EmailClaim)
	assert.Equal(t, "groups", config.Authentication.OAuth2.GroupsClaim)
}

func TestLoadConfigWithMissingFile(t *testing.T) {
	// Set the configuration file path to a non-existent file
	os.Args = []string{"cmd", "-conf", "non_existent_file.yaml"}

	// Load the configuration
	err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadTomlFile(t *testing.T) {
	// Create a temporary configuration file
	configContent := `
[log]
  level = "debug"

[authentication]
[authentication.oauth2]
enable = true
issuer = "https://example.com"
oidcProvider = "https://oidc.example.com"
loginUrl = "https://example.com/login"
logoutUrl = "https://example.com/logout"
oidc = true
responseType = "code"
clientId = "test-client-id"
clientSecret = "test-client-secret"
redirectUri = "https://example.com/callback"
skipIntrospection = false
tokenEndpoint = "https://example.com/token"
insecureSkipVerify = false
skipIssuerValidation = false
scope = "openid profile email"
strictDiscoveryDocumentValidation = true
jwksUrl = "https://example.com/jwks"
usernameClaim = "preferred_username"
emailClaim = "email"
groupsClaim = "groups"
`
	tmpFile, err := os.CreateTemp("", "config_test_*.toml")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(configContent))
	assert.NoError(t, err)
	tmpFile.Close()

	// Set the configuration file path to the temporary file
	os.Args = []string{"cmd", "-conf", tmpFile.Name()}

	// Load the configuration
	err = LoadConfig()
	assert.NoError(t, err)

	// Verify the configuration
	config := GetConfig()
	assert.NotNil(t, config)
	assert.Equal(t, "debug", config.Log.Level)
	assert.True(t, config.Authentication.OAuth2.Enable)
	assert.Equal(t, "https://example.com", config.Authentication.OAuth2.Issuer)
	assert.Equal(t, "https://oidc.example.com", config.Authentication.OAuth2.OidcProvider)
	assert.Equal(t, "https://example.com/login", config.Authentication.OAuth2.LoginUrl)
	assert.Equal(t, "https://example.com/logout", config.Authentication.OAuth2.LogoutUrl)
	assert.True(t, config.Authentication.OAuth2.Oidc)
	assert.Equal(t, "code", config.Authentication.OAuth2.ResponseType)
	assert.Equal(t, "test-client-id", config.Authentication.OAuth2.ClientId)
	assert.Equal(t, "test-client-secret", config.Authentication.OAuth2.ClientSecret)
	assert.Equal(t, "https://example.com/callback", config.Authentication.OAuth2.RedirectUri)
	assert.False(t, config.Authentication.OAuth2.SkipIntrospection)
}
