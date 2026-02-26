package config

import "github.com/spf13/viper"

var cfg *AppConfig

type AppConfig struct {
	App struct {
		Name  string
		Debug bool
		Env   string
		Port  uint16
	}

	Database struct {
		Postgres struct {
			WriteDSN string
			ReadDSN  string
		}
	}

	Clients struct {
		Payment struct {
			Address string
		}
		Inventory struct {
			Address string
		}
	}

	Temporal struct {
		Host      string
		Namespace string
	}
}

func loadConfig() {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	_ = viper.ReadInConfig()

	cfg = &AppConfig{}

	// App.
	cfg.App.Name = viper.GetString("APP_NAME")
	cfg.App.Debug = viper.GetBool("APP_DEBUG")
	cfg.App.Env = viper.GetString("APP_ENV")
	cfg.App.Port = uint16(viper.GetUint("APP_PORT"))
	// Database.
	cfg.Database.Postgres.ReadDSN = viper.GetString("DB_READ_DSN")
	cfg.Database.Postgres.WriteDSN = viper.GetString("DB_WRITE_DSN")
	// Clients.
	cfg.Clients.Payment.Address = viper.GetString("PAYMENT_SERVICE_ADDRESS")
	cfg.Clients.Inventory.Address = viper.GetString("INVENTORY_SERVICE_ADDRESS")
	// Temporal.
	cfg.Temporal.Host = viper.GetString("TEMPORAL_HOST")
	cfg.Temporal.Namespace = viper.GetString("TEMPORAL_NAMESPACE")

}

func Config() *AppConfig {
	if cfg == nil {
		loadConfig()
	}

	return cfg
}
