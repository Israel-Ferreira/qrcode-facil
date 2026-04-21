package usecases

import (
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/pkg/requests"
	"github.com/skip2/go-qrcode"
)

const DEFAULT_QRCODE_SIZE int = 256

type GenerateQrCodeUseCase interface {
	Execute(requests.GenerateQrCodeReq) ([]byte, error)
}

type GenerateQrCodeUseCaseImpl struct{}

func (g *GenerateQrCodeUseCaseImpl) Execute(request requests.GenerateQrCodeReq) ([]byte, error) {

	png, err := qrcode.Encode(request.SiteUrl, qrcode.Medium, DEFAULT_QRCODE_SIZE)

	if err != nil {
		return nil, err
	}

	return png, nil
}

func NewGenerateQrCodeUseCase() GenerateQrCodeUseCase {
	return &GenerateQrCodeUseCaseImpl{}
}
