package dtos

import (
	"fmt"
	"maas-proxy/internal/config"
	"strings"
)

type ConfigDto struct {
	Production    bool             `json:"production"`
	UseHash       bool             `json:"useHash"`
	EnableOauth   bool             `json:"enableOauth"`
	AuthConfig    AuthConfig       `json:"authConfig"`
	MapConfig     MapConfig        `json:"mapConfig"`
	Features      []string         `json:"features"`
	Title         string           `json:"title"`
	Storage       StorageConfig    `json:"storage"`
	UiSettings    UiSettingsConfig `json:"uiSettings"`
	UsernameClaim string           `json:"usernameClaim"`
	EmailClaim    string           `json:"emailClaim"`
}

type StorageConfig struct {
	Type       string `json:"type"`
	Protocol   string `json:"protocol"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Bucket     string `json:"bucket"`
	PathPrefix string `json:"pathPrefix"`
}

type AuthConfig struct {
	Issuer                            string `json:"issuer"`
	ClientID                          string `json:"clientId"`
	Oidc                              bool   `json:"oidc"`
	ResponseType                      string `json:"responseType"`
	LoginUrl                          string `json:"loginUrl"`
	LogoutUrl                         string `json:"logoutUrl"`
	Scope                             string `json:"scope"`
	StrictDiscoveryDocumentValidation bool   `json:"strictDiscoveryDocumentValidation"`
	ShowDebugInformation              bool   `json:"showDebugInformation"`
	RedirectUri                       string `json:"redirectUri"`
	TokenEndpoint                     string `json:"tokenEndpoint"`
	SkipIssuerValidation              bool   `json:"skipIssuerValidation"`
	Organization                      string `json:"organization"`
	ApplicationName                   string `json:"applicationName"`
}

type Theme struct {
	Name string `json:"name"`
}

type MapConfig struct {
	InitialState MapInitialState `json:"initialState"`
	BaseLayer    MapBaseLayer    `json:"baseLayer"`
}

type MapInitialState struct {
	Lng  float64 `json:"lng"`
	Lat  float64 `json:"lat"`
	Zoom float64 `json:"zoom"`
}

type MapBaseLayer struct {
	Name     string `json:"name"`
	StyleUrl string `json:"styleUrl"`
}

type Sink struct {
	Path string `json:"path"`
}
type RuleEngineConfig struct {
	Sink Sink `json:"sink"`
}

type MlflowConfig struct {
	DockerArtifactory string `json:"dockerArtifactory"`
}

type UiSettingsConfig struct {
	Url     string `json:"url"`
	Favicon string `json:"favicon"`
}

func NewConfigurationDto(conf *config.Configuration) ConfigDto {
	if conf.Authentication.OAuth2.EmailClaim == "" {
		conf.Authentication.OAuth2.EmailClaim = "email"
	}
	if conf.Authentication.OAuth2.UsernameClaim == "" {
		conf.Authentication.OAuth2.UsernameClaim = "sub"
	}

	isLocal := func(path string) bool {
		return !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://")
	}

	uiUrl := conf.UiSettings.Url
	favicon := conf.UiSettings.Favicon

	if isLocal(uiUrl) && !strings.HasPrefix(uiUrl, "/assets") {
		uiUrl = fmt.Sprintf("/api%s", uiUrl)
	} else if isLocal(uiUrl) && strings.HasPrefix(uiUrl, "/assets") {
		uiUrl = fmt.Sprintf("/api%s", uiUrl)
	}

	if isLocal(favicon) && !strings.HasPrefix(favicon, "/assets") {
		favicon = fmt.Sprintf("/api%s", favicon)
	} else if isLocal(favicon) && strings.HasPrefix(favicon, "/assets") {
		favicon = fmt.Sprintf("/api%s", favicon)
	}

	//clients := (*wm.ClientAuth).GetUserFeatures(r)

	// enabledFeatures := make([]string, 0, len(configs.Features))
	// for featureKey, enabled := range configs.Features {
	// 	if !enabled {
	// 		continue
	// 	}
	// 	formattedString := strings.ToUpper(strings.ReplaceAll(featureKey, "_", ":"))
	// 	enabledFeatures = append(enabledFeatures, formattedString)
	// }

	wac := ConfigDto{
		Production:  conf.Service.Production,
		UseHash:     conf.Service.UseHash,
		EnableOauth: conf.Authentication.OAuth2.Enable,
		Title:       conf.Service.Title,
		AuthConfig: AuthConfig{
			Issuer:                            conf.Authentication.OAuth2.Issuer,
			ClientID:                          conf.Authentication.OAuth2.ClientId,
			Oidc:                              conf.Authentication.OAuth2.Oidc,
			ResponseType:                      conf.Authentication.OAuth2.ResponseType,
			LoginUrl:                          conf.Authentication.OAuth2.LoginUrl,
			LogoutUrl:                         conf.Authentication.OAuth2.LogoutUrl,
			Scope:                             conf.Authentication.OAuth2.Scope, // "openid profile email",
			StrictDiscoveryDocumentValidation: conf.Authentication.OAuth2.StrictDiscoveryDocumentValidation,
			ShowDebugInformation:              conf.Authentication.OAuth2.ShowDebugInformation,
			RedirectUri:                       conf.Authentication.OAuth2.RedirectUri,
			TokenEndpoint:                     conf.Authentication.OAuth2.TokenEndpoint,
			Organization:                      conf.Authentication.OAuth2.Organization,
			ApplicationName:                   conf.Authentication.OAuth2.ApplicationName,
		},
		UsernameClaim: conf.Authentication.OAuth2.UsernameClaim,
		EmailClaim:    conf.Authentication.OAuth2.EmailClaim,
		MapConfig: MapConfig{
			InitialState: MapInitialState{
				Lng:  conf.Map.InitialState.Longitude,
				Lat:  conf.Map.InitialState.Latitude,
				Zoom: conf.Map.InitialState.Zoom,
			},
			BaseLayer: MapBaseLayer{
				Name:     conf.Map.BaseLayer.Name,
				StyleUrl: conf.Map.BaseLayer.StyleUrl,
			},
		},
		UiSettings: UiSettingsConfig{
			Url:     uiUrl,
			Favicon: favicon,
		},
		// Features: enabledFeatures,
		// Theme: Theme{
		// 	Name: configs.Theme.Name,
		// },
		// Title: configs.Title,
		// Storage: StorageConfig{
		// 	Type:       configs.Storage.Type,
		// 	Protocol:   configs.Storage.Protocol,
		// 	Host:       configs.Storage.Host,
		// 	Port:       configs.Storage.Port,
		// 	Bucket:     configs.Storage.Bucket,
		// 	PathPrefix: configs.Storage.PathPrefix,
		// },

		// UiSettings: configs.UiSettings,
	}

	return wac
}
