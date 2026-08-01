package config
import(
	"fmt"
	"context" //used in almost every mongoDB operation
	"go.mongodb.org/mongo-driver/mongo" //this gives us types like mongo.Client .Database .Collection
	"go.mongodb.org/mongo-driver/mongo/options"

)
var MongoClient *mongo.Client //this stores MongoDB connection
var MongoDB *mongo.Database //stores selected database


func ConnectMongo(cfg *Config) error{
	
	//create mongoDB client
	ctx:=context.Background() //context is a control object for an operation
	clientOptions:=options.Client().ApplyURI(cfg.Mongo.URI) //creates a configuration object for mongoDB client

	//create the client
	client, err:=mongo.Connect(ctx, clientOptions)
	if err!=nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	
	//ping MongoDB

	err=client.Ping(ctx,nil)
	if err!=nil {
		return fmt.Errorf("failed to ping MongoDB: %w",err)
	}

	//Store the client
	MongoClient=client

	//select the database
	MongoDB=client.Database(cfg.Mongo.Database)

	return nil
}