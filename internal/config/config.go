package config

type Config struct {
	APIUrl    string
	ShopUrl   string
	BatchSize int
	FileName  string
}

func NewConfig() *Config {
	return &Config{
		APIUrl:    "https://demo.beseller.com/graphql?token=c2b05afc61b8d243e0c10b46a677cbf4eb98d09c",
		ShopUrl:   "https://demo.beseller.com",
		BatchSize: 100,
		FileName:  "data.yml",
	}
}
