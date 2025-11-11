package casdoor

import (
	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
)

type CasdoorConfig struct {
	CasdoorEndpoint string
	ClientID        string
	ClientSecret    string
	CasdoorOrgName  string
	ApplicationName string
}

func InitCasdoor(config CasdoorConfig) {
	casdoorsdk.InitConfig(config.CasdoorEndpoint, config.ClientID, config.ClientSecret, "", config.CasdoorOrgName, config.ApplicationName)
}
