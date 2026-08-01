package config

//define ServerConfig
type ServerConfig struct {
	Port        int    `json:"port"`
	Environment string `json:"environment"`
}

//define postgresConfig
type PostgresConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"` //which database to connect
	SSLMode  string `json:"sslmode"`  //postgreSQL configuration
}

//define mongoConfig
type MongoConfig struct {
	URI      string `json:"uri"`
	Database string `json:"database"`
}

//define redisConfig
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"` //redis uses a database number 0,1,2,....
}

//define config
type Config struct {
	Server   ServerConfig   `json:"server"`
	Postgres PostgresConfig `json:"postgres"`
	Mongo    MongoConfig    `json:"mongo"`
	Redis    RedisConfig    `json:"redis"`
	JWT      JWTConfig      `json:"jwt"`
}

//define config.json
type Configurations struct {
	Local Config `json:"local"`
	Dev   Config `json:"dev"`
	Prod  Config `json:"prod"`
}

//define JWT.json
type JWTConfig struct {
	Secret      string `json:"secret"`
	ExpireHours int    `json:"expire_hours"`
}
