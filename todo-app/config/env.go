package config
import (
	"fmt" //used for meaningful error messages
	"os" //to read env variables
	"encoding/json"
	"github.com/joho/godotenv"
)

// LoadConfig loads the application configuration.
func LoadConfig() (*Config, error) {
	/*--Why return *Config?Because the configuration can become fairly large, 
	and returning a pointer avoids copying the whole struct.
	  --Why return error?Because loading configuration can fail:
	-Missing .env       -Invalid port
	-Missing password   -Invalid Redis DB*/
	
	//load .env file
	err:=godotenv.Load()
	if err!=nil {
		return nil, fmt.Errorf("failed to load .env file: %w",err)
	}

	//read environment name
	environment:=os.Getenv("APP_ENV")
	if environment==""{
		return nil, fmt.Errorf("APP_ENV is not set")
	}

	//read config.json file
	file, err:=os.ReadFile("resources/config.json")
	if err!=nil{
		return nil, fmt.Errorf("failed to read config file: %w",err)
	}

	//create variable to store complete json configuration
	var configurations Configurations
	
	//convert json to Go struct
	err=json.Unmarshal(file, &configurations)
	if err!=nil {
		return nil, fmt.Errorf("failed to parse config.json: %w",err)
	}

	switch environment {
	case "local":
		return &configurations.Local, nil

	case "dev":
		return &configurations.Dev, nil

	case "prod":
		return &configurations.Prod, nil

	default:
		return nil, fmt.Errorf("invalid APP_ENV value: %s", environment)
	}
}
