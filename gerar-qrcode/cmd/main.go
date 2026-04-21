package main

import (
	"log"
	"os"

	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/config"
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/handlers"
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/repositories"
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/usecases"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Sem Problema")
	}

	// Lendo as variáveis de ambiente
	mongoUri := os.Getenv("MONGO_DB_URI_CONNECTION")

	if mongoUri == "" {
		log.Fatal("MONGO_DB_URI_CONNECTION não definido")
	}

	// Iniciando a conexão com o MongoDB
	mongoClient, err := config.InitDbConnection(mongoUri)

	if err != nil {
		log.Fatal("Erro ao conectar ao MongoDB:", err)
	}
	defer config.DisconnectDb(mongoClient)

	database := config.InstanceDb(mongoClient)

	// Configurando o S3 Client
	s3Client, err := config.InitS3Client()

	if err != nil {
		log.Fatal("Erro ao configurar o S3 Client:", err)
	}

	// repositories
	qrCodeInfoRepo := repositories.NewQrCodeRepository(database)

	// Instanciando os usecases
	generateQrCodeUc := usecases.NewGenerateQrCodeUseCase()
	uploadQrCodeUc := usecases.NewUploadQrCodeImgUseCase(s3Client, os.Getenv("AWS_S3_BUCKET_NAME"))
	saveQrCodeInfoUc := usecases.NewSaveQrCodeInfoUseCase(qrCodeInfoRepo)

	// Instanciando o Handler
	handler := handlers.NewQrCodeHandler(generateQrCodeUc, uploadQrCodeUc, saveQrCodeInfoUc)

	router := gin.Default()
	router.Use(gin.Logger())

	router.Use(cors.Default())

	router.POST("/generate-qrcode", handler.GenerateQrCode)

	router.Run(":6478")
}
