package config

import (
	"errors"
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

type AppEnv string

const (
	EnvDev  AppEnv = "dev"
	EnvTest AppEnv = "test"
	EnvProd AppEnv = "prod"
)

type Config struct {
	AppEnv          AppEnv
	DatabaseURL     string
	PaymentProvider PaymentProvider
	GateDriver      GateDriver
	Mpesa           MpesaConfig
	HttpAddr        string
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
	var problems []error
	required := func(key string) string {
		v, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(v) == "" {
			problems = append(problems, fmt.Errorf("missing required environment variable: %s", key))
		}
		return v
	}

	optional := func(key string, fallback string) string {
		if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
			return v
		}
		return fallback
	}
	paymentProvider := PaymentProvider(optional("PAYMENT_PROVIDER", string(ProviderFake)))

	useMpesa := string(paymentProvider) == string(ProviderMpesa)
	requiredIf := func(key string, cond bool) string {
		if cond {
			return required(key)
		}
		return optional(key, "")
	}

	cfg := Config{
		DatabaseURL:     required("DATABASE_URL"),
		AppEnv:          AppEnv(optional("APP_ENV", string(EnvDev))),
		PaymentProvider: paymentProvider,
		GateDriver:      GateDriver(optional("GATE_DRIVER", string(DriverFake))),
		HttpAddr:        optional("HTTP_ADDR", "127.0.0.1:8080"),
	}

	mpesaCfg := MpesaConfig{
		MpesaConsumerKey:    requiredIf("MPESA_CONSUMER_KEY", useMpesa),
		MpesaConsumerSecret: requiredIf("MPESA_CONSUMER_SECRET", useMpesa),
		MpesaShortCode:      requiredIf("MPESA_SHORTCODE", useMpesa),
		MpesaPassKey:        requiredIf("MPESA_PASSKEY", useMpesa),
		MpesaCallbackURL:    requiredIf("MPESA_CALLBACK_URL", useMpesa),
		MpesaCallBackSecret: requiredIf("MPESA_CALLBACK_SECRET", useMpesa),
		MpesaBaseURL:        requiredIf("MPESA_BASE_URL", useMpesa),
	}

	switch cfg.PaymentProvider {
	case ProviderFake:
	case ProviderMpesa:
		cfg.Mpesa = mpesaCfg
	default:
		problems = append(problems, fmt.Errorf("invalid payment provider: %s", cfg.PaymentProvider))
	}

	switch cfg.GateDriver {
	case DriverFake:
	case DriverMikrotik:
	case DriverUbiquiti:
	default:
		problems = append(problems, fmt.Errorf("invalid gate driver: %s", cfg.GateDriver))
	}

	switch cfg.AppEnv {
	case EnvDev:
	case EnvTest:
	case EnvProd:
	default:
		problems = append(problems, fmt.Errorf("invalid app environment: %s", cfg.AppEnv))
	}

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", errors.Join(problems...))
	}
	return cfg, nil

}
