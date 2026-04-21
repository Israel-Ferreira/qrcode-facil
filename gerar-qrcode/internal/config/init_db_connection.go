package config

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func InitDbConnection(dbUri string) (*mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(dbUri))

	if err != nil {
		return nil, err
	}

	return client, nil
}

func InstanceDb(client *mongo.Client) *mongo.Database {
	return client.Database("qrcode-facil")
}

func DisconnectDb(client *mongo.Client) {
	err := client.Disconnect(context.TODO())
	if err != nil {
		panic(err)
	}
}
