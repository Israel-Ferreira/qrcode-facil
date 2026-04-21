package usecases

import (
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/models"
	"github.com/Israel-Ferreira/qrcode-facil/gerar-qrcode/internal/repositories"
)

type SaveQrCodeInfoUCase interface {
	Execute(siteUrl, qrCodeurl string) (string, error)
}

type SaveQrCodeInfoUCaseImpl struct {
	qrCodeRepo repositories.QrCodeRepository
}

func (s *SaveQrCodeInfoUCaseImpl) Execute(siteUrl, qrCodeUrl string) (string, error) {

	qrCodeInfo := models.QrCode{SiteUrl: siteUrl, ImageUrl: qrCodeUrl}

	result, err := s.qrCodeRepo.SaveQrCode(qrCodeInfo)

	if err != nil {
		return "", err
	}

	return result, nil
}

func NewSaveQrCodeInfoUseCase(qrCodeRepo repositories.QrCodeRepository) SaveQrCodeInfoUCase {
	return &SaveQrCodeInfoUCaseImpl{
		qrCodeRepo: qrCodeRepo,
	}
}
