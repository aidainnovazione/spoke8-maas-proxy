package config

type Authentication struct {
	OAuth2 OAuth2Config `toml:"oauth2" yaml:"oauth2"`
}

type OAuth2Config struct {
	Enable                            bool   `toml:"enable" yaml:"enable"`
	Issuer                            string `toml:"issuer" yaml:"issuer"`
	OidcProvider                      string `toml:"oidcProvider" yaml:"oidcProvider"`
	LoginUrl                          string `toml:"loginUrl" yaml:"loginUrl"`
	LogoutUrl                         string `toml:"logoutUrl" yaml:"logoutUrl"`
	Oidc                              bool   `toml:"oidc" yaml:"oidc"`
	ResponseType                      string `toml:"responseType" yaml:"responseType"`
	ClientId                          string `toml:"clientId" yaml:"clientId"`
	ClientSecret                      string `toml:"clientSecret" yaml:"clientSecret"`
	RedirectUri                       string `toml:"redirectUri" yaml:"redirectUri"`
	SkipIntrospection                 bool   `toml:"skipIntrospection" yaml:"skipIntrospection"`
	TokenEndpoint                     string `toml:"tokenEndpoint" yaml:"tokenEndpoint"`
	InsecureSkipVerify                bool   `toml:"insecureSkipVerify" yaml:"insecureSkipVerify"`
	SkipIssuerValidation              bool   `toml:"skipIssuerValidation" yaml:"skipIssuerValidation"`
	Scope                             string `toml:"scope" yaml:"scope"`
	StrictDiscoveryDocumentValidation bool   `toml:"strictDiscoveryDocumentValidation" yaml:"strictDiscoveryDocumentValidation"`
	JwksUrl                           string `toml:"jwksUrl" yaml:"jwksUrl"`
	UsernameClaim                     string `toml:"usernameClaim" yaml:"usernameClaim"`
	EmailClaim                        string `toml:"emailClaim" yaml:"emailClaim"`
	GroupsClaim                       string `toml:"groupsClaim" yaml:"groupsClaim"`
	ShowDebugInformation              bool   `toml:"showDebugInformation" yaml:"showDebugInformation"`
	Organization                      string `toml:"organization" yaml:"organization"`
	ApplicationName                   string `toml:"applicationName" yaml:"applicationName"`
}
