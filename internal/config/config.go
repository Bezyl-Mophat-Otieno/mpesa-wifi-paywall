package config

import (
	"fmt"
	"os"
	"strings"
)

type GateDriver string

const (
	DriverMikrotik GateDriver = "mikrotik"
	DriverUbiquiti GateDriver = "ubiquiti"
	DriverFake     GateDriver = "fake"
)

type PaymentProvider string

const (
	ProviderMpesa PaymentProvider = "mpesa"
	ProviderFake  PaymentProvider = "fake"
)

type Config struct {
	AppEnv          string
	DatabaseURL     string
	PaymentProvider PaymentProvider
	GateDriver      GateDriver
	MpesaConfig     MpesaConfig
}

type MpesaConfig struct {
	MpesaConsumerKey    string
	MpesaConsumerSecret string
	MpesaShortCode      string
	MpesaPassKey        string
	MpesaCallbackURL    string
	MpesaCallBackSecret string
	MpesaBaseURL        string
}

func Load() (Config, error) {
	var problems []string
	required := func(key string) string {
		v, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(v) == "" {
			problems = append(problems, key)
		}
		return v
	}

	optional := func(key string, fallback string) string {
		if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
			return v
		}
		return fallback
	}

	useMpesa := optional("PAYMENT_PROVIDER", string(ProviderFake)) == string(ProviderMpesa)
	requiredIf := func(key string, cond bool) string {
		if cond {
			return required(key)
		}
		return optional(key, "")
	}

	cfg := Config{
		DatabaseURL:     required("DATABASE_URL"),
		AppEnv:          optional("APP_ENV", "dev"),
		PaymentProvider: PaymentProvider(optional("PAYMENT_PROVIDER", string(ProviderFake))),
		GateDriver:      GateDriver(optional("GATE_DRIVER", string(DriverFake))),
		MpesaConfig: MpesaConfig{
			MpesaConsumerKey:    requiredIf("MPESA_CONSUMER_KEY", useMpesa),
			MpesaConsumerSecret: requiredIf("MPESA_CONSUMER_SECRET", useMpesa),
			MpesaShortCode:      requiredIf("MPESA_SHORTCODE", useMpesa),
			MpesaPassKey:        requiredIf("MPESA_PASSKEY", useMpesa),
			MpesaCallbackURL:    requiredIf("MPESA_CALLBACK_URL", useMpesa),
			MpesaCallBackSecret: requiredIf("MPESA_CALLBACK_SECRET", useMpesa),
			MpesaBaseURL:        requiredIf("MPESA_BASE_URL", useMpesa),
			MpesaCallbackSecret: requiredIf("MPESA_CALLBACK_SECRET", useMpesa)
		},
	}
	if len(problems) > 0 {
		return config, fmt.Errorf("missing required environment variables: %s", strings.Join(problems, ", "))
	}
	return config, nil

}
