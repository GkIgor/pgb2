package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"pgb2/internal/testutil"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestUploadFileSuccess(t *testing.T) {
	// Cria um arquivo dummy para teste
	tempDir := t.TempDir()

	filePath := filepath.Join(tempDir, "test_dump.sql.gz")

	err := os.WriteFile(filePath, []byte("dummy dump content"), 0644) // err declared here

	if err != nil {
		t.Fatalf("Falha ao criar arquivo dummy: %v", err)
	}

	defer os.Remove(filePath) // Limpa o arquivo dummy

	// Mock do cliente S3
	mockClient := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			if aws.ToString(params.Bucket) != "test-bucket" {
				t.Errorf("Esperava o bucket 'test-bucket', obteve '%s'", aws.ToString(params.Bucket))
			}

			if aws.ToString(params.Key) != "test_dump.sql.gz" {
				t.Errorf("Esperava a chave 'test_dump.sql.gz', obteve '%s'", aws.ToString(params.Key))
			}

			// Lê o corpo para garantir que foi passado corretamente
			_, err := io.ReadAll(params.Body)

			if err != nil {
				t.Errorf("Falha ao ler o corpo: %v", err)
			}

			return &s3.PutObjectOutput{}, nil // Simula sucesso
		},
	}
	originalS3Client := S3Client
	S3Client = mockClient
	defer func() { S3Client = originalS3Client }() // Restaura o cliente original
	defer ResetS3ClientOnce()

	err = UploadFile(filePath, "test-bucket", "us-east-1") // re-assign err
	if err != nil {
		t.Errorf("UploadFile falhou inesperadamente: %v", err)
	}
}

func TestUploadFileFailure(t *testing.T) {
	// Cria um arquivo dummy para teste
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test_dump.sql.gz")
	err := os.WriteFile(filePath, []byte("dummy dump content"), 0644) // err declared here
	if err != nil {
		t.Fatalf("Falha ao criar arquivo dummy: %v", err)
	}
	defer os.Remove(filePath) // Limpa o arquivo dummy

	// Mock do cliente S3 para retornar um erro
	mockClient := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return nil, errors.New("erro de upload S3 mock") // Simula falha
		},
	}
	originalS3Client := S3Client
	S3Client = mockClient
	defer func() { S3Client = originalS3Client }() // Restaura o cliente original
	defer ResetS3ClientOnce()

	err = UploadFile(filePath, "test-bucket", "us-east-1") // re-assign err
	if err == nil {
		t.Errorf("Esperava-se que UploadFile falhasse, mas obteve sucesso")
	}
	if !strings.Contains(err.Error(), "erro de upload S3 mock") {
		t.Errorf("Esperava que a mensagem de erro contivesse 'erro de upload S3 mock', obteve: %s", err.Error())
	}
}

func TestUploadFileOpenFailure(t *testing.T) {
	// Caminho para um arquivo inexistente
	filePath := "/non/existent/path/test_dump.sql.gz"

	// Garante que o S3Client seja resetado para este teste
	originalS3Client := S3Client
	S3Client = nil // Garante que o cliente não seja mockado para este caso de teste
	defer func() { S3Client = originalS3Client }()
	defer ResetS3ClientOnce()

	var err error                                          // Declare err here for this scope
	err = UploadFile(filePath, "test-bucket", "us-east-1") // Assign err
	if err == nil {
		t.Errorf("Esperava-se que UploadFile falhasse, mas obteve sucesso")
	}
	if !strings.Contains(err.Error(), "falha ao abrir o arquivo") {
		t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao abrir o arquivo', obteve: %s", err.Error())
	}
}
