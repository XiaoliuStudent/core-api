package config

type Config struct {
	Server   Server   `yaml:"server"`
	DataBase DataBase `yaml:"database"`
}

type Server struct {
	Addr string `yaml:"addr"`
}

type DataBase struct {
	DSN     string `yaml:"dsn"`
	MaxIdle uint   `yaml:"max_idle"`
	MaxOpen uint   `yaml:"max_open"`
}
