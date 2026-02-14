package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"pgb2/internal/testutil"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestUploadFileSuccess(t *testing.T) {
	// Cria um arquivo dummy para teste
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test_dump.sql.gz")
	err := os.WriteFile(filePath, []byte("dummy dump content"), 0644)
	if err != nil {
		t.Fatalf("Falha ao criar arquivo dummy: %v", err)
	}
	defer os.Remove(filePath)

	// Mock do cliente S3
	mockClient := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return &s3.PutObjectOutput{}, nil
		},
	}
	S3Client = mockClient
	defer func() { S3Client = nil }()
	defer ResetS3ClientOnce()

	err = UploadFile(filePath, "test-bucket", "us-east-1", "") // Passa endpoint vazio
	if err != nil {
		t.Errorf("UploadFile falhou inesperadamente: %v", err)
	}
}

func TestUploadFileFailure(t *testing.T) {
	// Cria um arquivo dummy para teste
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test_dump.sql.gz")
	err := os.WriteFile(filePath, []byte("dummy dump content"), 0644)
	if err != nil {
		t.Fatalf("Falha ao criar arquivo dummy: %v", err)
	}
	defer os.Remove(filePath)

	// Mock do cliente S3 para retornar um erro
	mockClient := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return nil, errors.New("erro de upload S3 mock")
		},
	}
	S3Client = mockClient
	defer func() { S3Client = nil }()
	defer ResetS3ClientOnce()

	err = UploadFile(filePath, "test-bucket", "us-east-1", "") // Passa endpoint vazio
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
	S3Client = nil
	defer ResetS3ClientOnce()

	err := UploadFile(filePath, "test-bucket", "us-east-1", "") // Passa endpoint vazio
	if err == nil {
		t.Errorf("Esperava-se que UploadFile falhasse, mas obteve sucesso")
	}
	if !strings.Contains(err.Error(), "falha ao abrir o arquivo") {
		t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao abrir o arquivo', obteve: %s", err.Error())
	}
}

func TestUploadFileWithCustomEndpoint(t *testing.T) {
	// Cria um arquivo dummy para teste
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test_dump.sql.gz")
	err := os.WriteFile(filePath, []byte("dummy dump content"), 0644)
	if err != nil {
		t.Fatalf("Falha ao criar arquivo dummy: %v", err)
	}
	defer os.Remove(filePath)

	// Mock do cliente S3
	mockClient := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return &s3.PutObjectOutput{}, nil
		},
	}
	S3Client = mockClient
	defer func() { S3Client = nil }()
	defer ResetS3ClientOnce()

	customEndpoint := "https://my-custom-s3.com"
	// Esta é uma verificação indireta. A lógica real está dentro do initS3Client.
	// Para um teste mais robusto, precisaríamos de uma interface para config.LoadDefaultConfig,
	// mas para este escopo, estamos garantindo que a chamada não falhe.
	err = UploadFile(filePath, "test-bucket", "us-east-1", customEndpoint)
	if err != nil {
		t.Errorf("UploadFile com endpoint customizado falhou inesperadamente: %v", err)
	}
}
