package config

import (
	"crypto/rsa"
	"os"

	"github.com/UniPro-tech/UniQUE-Auth/internal/settings"
)

type Config struct {
	Env           string
	AppName       string
	Version       string
	FrontendURL   string
	IssuerURL     string
	MailServerURL string
	KeyPaths      KeyPathsConfig
	KeyPairs      []KeyPairConfig
	WebAuthn      WebAuthnConfig
}

// WebAuthnConfig holds the configuration for WebAuthn (passkey) support.
type WebAuthnConfig struct {
	RPID          string
	RPDisplayName string
	Origin        string
	Debug         bool
}

type KeyPathsConfig struct {
	KeyType         string
	PublicKeysPath  string
	PrivateKeysPath string
}

type KeyPairConfig struct {
	PublicKey  rsa.PublicKey
	PrivateKey rsa.PrivateKey
}

// envが設定されていない場合のデフォルト値
var (
	Version   = "latest"
	GitCommit = "unknown"
	GitBranch = "unknown"
)

var (
	AppName     = "UniQUE"
	FrontendURL = "http://localhost:3000"
	IssuerURL   = "http://localhost:8080"
	KeyPaths    = KeyPathsConfig{
		KeyType:         "RSA",
		PublicKeysPath:  "../keys/public",
		PrivateKeysPath: "../keys/private",
	}
)

func LoadConfig(databaseValues ...map[string]string) *Config {
	values := map[string]string{}
	if len(databaseValues) > 0 && databaseValues[0] != nil {
		values = databaseValues[0]
	}
	version := Version

	if Version == "latest" {
		version = GitBranch + "@" + GitCommit
	} else {
		version = Version + "+" + GitCommit
	}

	// envから設定を読み込む
	AppNameEnv := settings.Resolve(values, "CONFIG_APP_NAME", "application.name", AppName)
	FrontendURLEnv := os.Getenv("CONFIG_FRONTEND_URL")
	if FrontendURLEnv == "" {
		FrontendURLEnv = FrontendURL
	}
	IssuerURLEnv := os.Getenv("CONFIG_ISSUER_URL")
	if IssuerURLEnv == "" {
		IssuerURLEnv = IssuerURL
	}
	MailServerURLEnv := os.Getenv("CONFIG_MAIL_SERVER_URL")
	if MailServerURLEnv == "" {
		MailServerURLEnv = "http://mailserver:8080"
	}
	KeyPathEnv := KeyPathsConfig{
		KeyType:         os.Getenv("CONFIG_KEY_TYPE"),
		PublicKeysPath:  os.Getenv("CONFIG_KEY_PUBLIC_PATH"),
		PrivateKeysPath: os.Getenv("CONFIG_KEY_PRIVATE_PATH"),
	}
	if KeyPathEnv.PublicKeysPath == "" {
		KeyPathEnv.PublicKeysPath = KeyPaths.PublicKeysPath
	}
	if KeyPathEnv.PrivateKeysPath == "" {
		KeyPathEnv.PrivateKeysPath = KeyPaths.PrivateKeysPath
	}
	if KeyPathEnv.KeyType == "" {
		KeyPathEnv.KeyType = KeyPaths.KeyType
	}
	keyPairs, err := ParseKeys(KeyPathEnv)
	if err != nil {
		panic(err)
	}

	webauthnDebug := false
	if os.Getenv("CONFIG_WEBAUTHN_DEBUG") == "true" {
		webauthnDebug = true
	}

	return &Config{
		Env:           os.Getenv("ENV"),
		AppName:       AppNameEnv,
		FrontendURL:   FrontendURLEnv,
		IssuerURL:     IssuerURLEnv,
		MailServerURL: MailServerURLEnv,
		Version:       version,
		KeyPaths:      KeyPathEnv,
		KeyPairs:      keyPairs,
		WebAuthn: WebAuthnConfig{
			RPID:          os.Getenv("CONFIG_WEBAUTHN_RPID"),
			RPDisplayName: os.Getenv("CONFIG_WEBAUTHN_RP_DISPLAY_NAME"),
			Origin:        os.Getenv("CONFIG_WEBAUTHN_ORIGIN"),
			Debug:         webauthnDebug,
		},
	}
}
