package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"pgb2/internal/logutil"
	"pgb2/internal/testutil"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	S3Client testutil.S3Client
	Once     sync.Once
)

func initS3Client(region, endpointURL string) error {
	var err error

	Once.Do(func() {
		var cfg aws.Config
		var configErr error

		if endpointURL != "" {
			// Para endpoints compatíveis com S3 (MinIO, Backblaze, etc.)
			resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{
					PartitionID:   "aws",
					URL:             endpointURL,
					SigningRegion: region,
				}, nil
			})
			cfg, configErr = config.LoadDefaultConfig(context.TODO(), config.WithRegion(region), config.WithEndpointResolverWithOptions(resolver))
		} else {
			// Para AWS S3 padrão
			cfg, configErr = config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
		}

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
func UploadFile(filePath, bucketName, region, endpointURL string) error {
	logutil.InfoLogger.Printf("Tentando fazer upload do arquivo '%s' para o bucket S3 '%s' na região '%s'...", filePath, bucketName, region)

	if S3Client == nil {
		if err := initS3Client(region, endpointURL); err != nil {
			return err
		}
	}

	file, err := os.Open(filePath)

	if err != nil {
		return fmt.Errorf("falha ao abrir o arquivo '%s': %w", filePath, err)
	}

	defer file.Close()

	_, fileName := filepath.Split(filePath)

	_, err = S3Client.PutObject(context.TODO(), &s3.PutObjectInput{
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
