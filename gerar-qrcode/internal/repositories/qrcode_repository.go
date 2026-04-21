package repositories

import (
	"context"

	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// CRUD Repository
type QrCodeRepository interface {
	GetByDocumentId(string) (models.QrCode, error)
	SaveQrCode(models.QrCode) (string, error)
	Delete(id string) error
	UpdateQrCodeImageUrl(id, imageUrl string) error
}

type QrCodeRepositoryImpl struct {
	mongoClient *mongo.Database
	collection  string
}

func (qrc *QrCodeRepositoryImpl) GetByDocumentId(id string) (models.QrCode, error) {
	instance := qrc.initializeInstance()
	ctx := context.TODO()

	var qrCodeInfo models.QrCode

	_id, err := bson.ObjectIDFromHex(id)

	if err != nil {
		return models.QrCode{}, err
	}

	filter := bson.D{{Key: "_id", Value: _id}}

	err = instance.FindOne(ctx, filter).Decode(&qrCodeInfo)

	if err != nil {
		return models.QrCode{}, err
	}

	return qrCodeInfo, nil
}

func (qrc *QrCodeRepositoryImpl) SaveQrCode(qrCodeInfo models.QrCode) (string, error) {
	instance := qrc.initializeInstance()
	ctx := context.TODO()

	result, err := instance.InsertOne(ctx, qrCodeInfo)

	if err != nil {
		return "", err
	}

	_id := result.InsertedID.(bson.ObjectID).Hex()

	return _id, nil
}

func (qrc *QrCodeRepositoryImpl) Delete(id string) error {
	return nil
}

func (qrc *QrCodeRepositoryImpl) UpdateQrCodeImageUrl(id, imageUrl string) error {
	return nil
}

func (qrc *QrCodeRepositoryImpl) initializeInstance() *mongo.Collection {
	return qrc.mongoClient.Collection(qrc.collection)
}

func NewQrCodeRepository(client *mongo.Database) QrCodeRepository {
	return &QrCodeRepositoryImpl{
		mongoClient: client,
		collection:  "qrcodes-gerados",
	}
}
