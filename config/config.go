package config

import "time"

type ApplicationConfig struct {
	SecretKey      string                    `json:"secretkey"`
	Database       map[string]DatabaseConfig `json:"database"`
	Signature      []SignatureElement        `json:"signature"`
	Port           PortConfig                `json:"port"`
	NewRelicCfg    NewRelicConfig            `json:"newrelic"`
	Log            Log                       `json:"log"`
	ContextTimeout int                       `json:"context_timeout"`
	GoogleConfig   GoogleConfig              `json:"googleConfig"`
	JWTConfig      JWTConfig                 `json:"jwtConfig"`
}

type JWTConfig struct {
	AccessTokenExp  int    `json:"accessTokenExp"`
	RefreshTokenExp int    `json:"refreshTokenExp"`
	SecretKey       string `json:"secretKey"`
}
type GoogleConfig struct {
	ClientId     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	RedirectURL  string `json:"redirectURL"`
}

type PortConfig struct {
	Host            string        `json:"host"`
	Service         int           `json:"service"`
	Profiler        int           `json:"profiler"`
	ServiceTimeout  time.Duration `json:"servicetimeout"`
	ProfilerTimeout time.Duration `json:"profilertimeout"`
}

type SignatureElement struct {
	AppVersion                string `json:"appVersion"`
	PublicKey64               string `json:"publicKeyBase64"`
	ClientSecret              string `json:"clientSecret"`
	ClientTokenExpireInSecond string `json:"clientTokenExpireInSecond"`
}

type DatabaseConfig struct {
	Username        string        `json:"username"`
	Password        string        `json:"password"`
	Hostname        string        `json:"hostname"`
	DBname          string        `json:"dbname"`
	Timeout         time.Duration `json:"timeout"`
	MaxOpenConns    int           `json:"maxopenconns"`
	MaxIdleConns    int           `json:"maxidleconns"`
	ConnMaxLifetime time.Duration `json:"connmaxlifetime"`
}

type RESTConfig struct {
	Host    string        `json:"host"`
	Timeout time.Duration `json:"timeout"`
}

type AuthService struct {
	RESTConfig
	TokenValidate string `json:"token_validate"`
}

type NewRelicConfig struct {
	Name       string `json:"name"`
	LicenseKey string `json:"license_key"`
	IngestKey  string `json:"ingest_key"`
	Region     string `json:"region"`
}

type Log struct {
	Request          bool `json:"request"`
	SuccessResponse  bool `json:"success_response"`
	FailedResponse   bool `json:"failed_response"`
	ExternalRequest  bool `json:"external_request"`
	ExternalResponse bool `json:"external_response"`
}
