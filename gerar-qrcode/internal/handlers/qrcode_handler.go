package handlers

import (
	"net/http"

	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/usecases"
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/pkg/requests"
	"github.com/gin-gonic/gin"
)

type QrCodeHandler struct {
	generateQrCodeUseCase usecases.GenerateQrCodeUseCase
	uploadQrCodeUseCase   usecases.UploadQrCodeImgUseCase
	saveQrCodeInfoUseCase usecases.SaveQrCodeInfoUCase
}

func (qrc *QrCodeHandler) GenerateQrCode(ctx *gin.Context) {
	var reqBody requests.GenerateQrCodeReq

	if err := ctx.Bind(&reqBody); err != nil {
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}

	qrCodeUrl, err := qrc.generateQrCodeUseCase.Execute(reqBody)

	if err != nil {
		ctx.AbortWithError(http.StatusUnprocessableEntity, err)
		return
	}

	objectUrl, err := qrc.uploadQrCodeUseCase.Execute(qrCodeUrl)

	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	id, err := qrc.saveQrCodeInfoUseCase.Execute(string(qrCodeUrl), objectUrl)

	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	msg := gin.H{
		"msg":       "QrCode gerado com sucesso",
		"id":        id,
		"objectUrl": objectUrl,
	}

	ctx.JSON(http.StatusCreated, msg)
}

func NewQrCodeHandler(generateQrCodeUc usecases.GenerateQrCodeUseCase, uploadQrCodeUc usecases.UploadQrCodeImgUseCase, saveQrCodeInfoUc usecases.SaveQrCodeInfoUCase) *QrCodeHandler {
	return &QrCodeHandler{
		generateQrCodeUseCase: generateQrCodeUc,
		uploadQrCodeUseCase:   uploadQrCodeUc,
		saveQrCodeInfoUseCase: saveQrCodeInfoUc,
	}
}
