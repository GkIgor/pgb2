package backup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"pgb2/internal/storage"
	"pgb2/internal/testutil"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestRunBackupSuccess(t *testing.T) {
	// Restaura a função original no final do teste.
	originalGenerateDump := generateDumpFunc
	defer func() { generateDumpFunc = originalGenerateDump }()

	// Mock de generateDumpFunc para simular sucesso.
	generateDumpFunc = func(host, user, password, dbName, port, tempDir, dumpCommand string) (string, error) {
		// Cria um arquivo dummy no diretório temporário fornecido pelo teste.
		dumpFile := filepath.Join(tempDir, "test.sql.gz")
		if err := os.WriteFile(dumpFile, []byte("dummy-content"), 0644); err != nil {
			return "", err
		}
		return dumpFile, nil
	}

	mockS3Client := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return &s3.PutObjectOutput{}, nil
		},
	}
	storage.S3Client = mockS3Client
	t.Cleanup(func() {
		storage.S3Client = nil
		storage.ResetS3ClientOnce()
	})

	err := RunBackup("host", "user", "pw", "db", "5432", "test-bucket", "us-east-1", "", "pg_dump")
	if err != nil {
		t.Fatalf("RunBackup falhou inesperadamente: %v", err)
	}
}

func TestRunBackupDumpFailure(t *testing.T) {
	originalGenerateDump := generateDumpFunc
	defer func() { generateDumpFunc = originalGenerateDump }()

	// Mock de generateDumpFunc para simular um erro.
	generateDumpFunc = func(host, user, password, dbName, port, tempDir, dumpCommand string) (string, error) {
		return "", errors.New("falha simulada ao gerar dump")
	}

	mockS3Client := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			t.Error("storage.UploadFile não deve ser chamado se a geração do dump falhar")
			return nil, nil
		},
	}
	storage.S3Client = mockS3Client
	t.Cleanup(func() {
		storage.S3Client = nil
		storage.ResetS3ClientOnce()
	})

	err := RunBackup("host", "user", "pw", "db", "5432", "test-bucket", "us-east-1", "", "pg_dump")
	if err == nil {
		t.Fatal("Esperava-se que RunBackup falhasse, mas obteve sucesso")
	}
	if !strings.Contains(err.Error(), "falha ao gerar dump do banco de dados") {
		t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao gerar dump do banco de dados', obteve: %v", err)
	}
}

func TestRunBackupUploadFailure(t *testing.T) {
	originalGenerateDump := generateDumpFunc
	defer func() { generateDumpFunc = originalGenerateDump }()

	// Mock de generateDumpFunc para simular sucesso.
	generateDumpFunc = func(host, user, password, dbName, port, tempDir, dumpCommand string) (string, error) {
		dumpFile := filepath.Join(tempDir, "test.sql.gz")
		if err := os.WriteFile(dumpFile, []byte("dummy-content"), 0644); err != nil {
			return "", err
		}
		return dumpFile, nil
	}

	mockS3Client := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			return nil, errors.New("erro de upload S3 mock")
		},
	}
	storage.S3Client = mockS3Client
	t.Cleanup(func() {
		storage.S3Client = nil
		storage.ResetS3ClientOnce()
	})

	err := RunBackup("host", "user", "pw", "db", "5432", "test-bucket", "us-east-1", "", "pg_dump")
	if err == nil {
		t.Fatal("Esperava-se que RunBackup falhasse, mas obteve sucesso")
	}
	if !strings.Contains(err.Error(), "falha ao enviar arquivo de dump para o S3") {
		t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao enviar arquivo de dump para o S3', obteve: %v", err)
	}
}
