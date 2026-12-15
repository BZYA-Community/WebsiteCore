package conf

// AccountSecurityConf holds startup-only settings. Never send the key to clients.
type AccountSecurityConf struct {
	PasskeyOrigin string `mapstructure:"passkey_origin"`
	PasskeyRPID   string `mapstructure:"passkey_rp_id"`
	TOTPKey       string `mapstructure:"totp_encryption_key"`
}

var AccountSecuritySetting *AccountSecurityConf
