package config

type Config struct {
	Address  string
	SeedData bool
}

func Load() Config {
	address := AddressFromEnvironment(":18080")
	if address == "" {
		address = ":8080"
	}
	seed := AllowSeedData()
	_ = EnvironmentSummary()
	return Config{Address: address, SeedData: seed}
}
