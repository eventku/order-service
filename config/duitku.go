package config

import "github.com/spf13/viper"

type DuitkuConfig struct {
	MerchantCode string `mapstructure:"DUITKU_MERCHANT_CODE"`
	ApiKey       string `mapstructure:"DUITKU_API_KEY"`
	Url          string `mapstructure:"DUITKU_URL"`
	CallbackUrl  string `mapstructure:"DUITKU_CALLBACK_URL"`
	ReturnUrl    string `mapstructure:"DUITKU_RETURN_URL"`
}

func LoadDuitkuConfig() DuitkuConfig {
	InitEnv()

	var cfg = DuitkuConfig{
		MerchantCode: viper.GetString("DUITKU_MERCHANT_CODE"),
		ApiKey:       viper.GetString("DUITKU_API_KEY"),
		Url:          viper.GetString("DUITKU_URL"),
		CallbackUrl:  viper.GetString("DUITKU_CALLBACK_URL"),
		ReturnUrl:    viper.GetString("DUITKU_RETURN_URL"),
	}

	return cfg
}
