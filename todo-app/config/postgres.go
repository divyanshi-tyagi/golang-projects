package config
import(
	"gorm.io/gorm"
	"fmt"
	_"github.com/lib/pq"
	"gorm.io/driver/postgres"
)
var DB *gorm.DB
func ConnectPostgres(cfg *Config) error {

	
	//build connection string
	connStr:=fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Database,
		cfg.Postgres.SSLMode,
	)

	//open database
	db, err:=gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err!=nil {
		return fmt.Errorf("failed to open postgres connection: %w",err)
	}

	//store connection
	DB=db

	fmt.Println("Connected to postgreSQL using GORM")
	
	//return error if something fails
	return nil
}