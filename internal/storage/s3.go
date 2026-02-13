package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"pgb2/internal/logutil"
	"pgb2/internal/testutil" // Importa o pacote testutil

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	S3Client testutil.S3Client // Variável exportada
	Once     sync.Once         // Variável exportada
)

func initS3Client(region string) error {
	var err error

	Once.Do(func() {
		cfg, configErr := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))

		if configErr != nil {
			err = fmt.Errorf("falha ao carregar a configuração do AWS SDK: %w", configErr)
			return
		}

		S3Client = s3.NewFromConfig(cfg)
	})

	return err
}

// ResetS3ClientOnce redefine a variável sync.Once para fins de teste.
// Isso permite que o S3Client seja reinicializado em execuções de teste subsequentes.
func ResetS3ClientOnce() {
	Once = sync.Once{}
}

// UploadFile faz o upload de um arquivo para o bucket S3 especificado.
func UploadFile(filePath, bucketName, region string) error {
	logutil.InfoLogger.Printf("Tentando fazer upload do arquivo '%s' para o bucket S3 '%s' na região '%s'...", filePath, bucketName, region)

	if S3Client == nil { // Usa S3Client exportado
		if err := initS3Client(region); err != nil {
			return err
		}
	}

	file, err := os.Open(filePath)

	if err != nil {
		return fmt.Errorf("falha ao abrir o arquivo '%s': %w", filePath, err)
	}

	defer file.Close()

	_, fileName := filepath.Split(filePath)

	_, err = S3Client.PutObject(context.TODO(), &s3.PutObjectInput{ // Usa S3Client exportado
		Bucket: aws.String(bucketName),
		Key:    aws.String(fileName),
		Body:   file,
	})

	if err != nil {
		return fmt.Errorf("falha ao fazer upload do arquivo para o S3: %w", err)
	}

	logutil.InfoLogger.Printf("Upload do arquivo '%s' para o bucket S3 '%s' como '%s' concluído com sucesso.", filePath, bucketName, fileName)

	return nil
}
