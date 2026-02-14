package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"pgb2/internal/dump"
	"pgb2/internal/logutil"
	"pgb2/internal/storage"
	"pgb2/internal/testutil"
	"strings"
	"testing"
	"time" // Adicionado para nome de arquivo dinâmico

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Helper para mocking de exec.Command no pacote dump
// Isso simulará o comportamento de GenerateDump criando um arquivo no caminho especificado.
func mockDumpExecCommand(t *testing.T, expectedFileName string, returnErr bool) { // tempDir removido
	dump.ExecCommand = func(name string, arg ...string) *exec.Cmd {
		args := []string{"-test.run=TestHelperProcess", "--", name}
		args = append(args, arg...)
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = []string{
			"GO_TEST_HELPER_PROCESS=1",
			"PGPASSWORD=test_password",
			fmt.Sprintf("DUMP_TEST_FILENAME=%s", expectedFileName),
			// DUMP_TEST_TEMP_DIR removido
		}
		if returnErr {
			cmd.Env = append(cmd.Env, "DUMP_TEST_ERROR=1")
		}
		return cmd
	}
}

// TestHelperProcess não é um teste real. É um helper para TestGenerateDump.
// Isso é usado por internal/dump/dump_test.go também.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_TEST_HELPER_PROCESS") != "1" {
		return
	}
	defer os.Exit(0)

	if os.Getenv("DUMP_TEST_ERROR") == "1" {
		fmt.Fprint(os.Stderr, "erro pg_dump simulado")
		os.Exit(1)
	}

	// Este TestHelperProcess é genérico e pode ser usado por dump_test.go
	// e outros testes que mockam dump.ExecCommand.
	// Ele extrai o nome do arquivo do argumento "-f" nos args do comando real.
	var dumpFilePath string
	args := os.Args
	for i, arg := range args {
		if arg == "-f" && i+1 < len(args) {
			dumpFilePath = args[i+1]
			break
		}
	}

	if dumpFilePath == "" {
		logutil.ErrorLogger.Println("Caminho do arquivo de dump não encontrado nos argumentos do comando para TestHelperProcess")
		os.Exit(1)
	}

	// Simula a criação do arquivo de dump
	// Garante que o diretório exista antes de criar o arquivo
	err := os.MkdirAll(filepath.Dir(dumpFilePath), 0755)
	if err != nil {
		logutil.ErrorLogger.Printf("Falha ao criar diretório de arquivo dummy de dump: %v", err)
		os.Exit(1)
	}
	f, err := os.Create(dumpFilePath)
	if err != nil {
		logutil.ErrorLogger.Printf("Falha ao criar arquivo dummy de dump: %v", err)
		os.Exit(1)
	}
	f.Close()
	fmt.Print("pg_dump bem-sucedido")
}

func TestRunBackupSuccess(t *testing.T) {
	originalDumpExecCommand := dump.ExecCommand
	originalS3Client := storage.S3Client
	defer func() {
		dump.ExecCommand = originalDumpExecCommand
		storage.S3Client = originalS3Client
		storage.ResetS3ClientOnce()
	}()

	// tempDir := t.TempDir() // Removido
	// Determina dinamicamente o nome do arquivo esperado com base na hora atual
	dbName := "test_db"
	timestamp := time.Now().Format("20060102150405")
	expectedS3Key := fmt.Sprintf("%s_%s.sql.gz", dbName, timestamp)

	// mockDumpExecCommand agora espera o nome do arquivo dinâmico
	mockDumpExecCommand(t, expectedS3Key, false)

	mockS3Client := &testutil.MockS3Client{
		PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			if aws.ToString(params.Bucket) != "test-bucket" {
				t.Errorf("Esperava o bucket 'test-bucket', obteve '%s'", aws.ToString(params.Bucket))
			}
			if aws.ToString(params.Key) != expectedS3Key { // Compara com a chave dinâmica
				t.Errorf("Esperava a chave '%s', obteve '%s'", expectedS3Key, aws.ToString(params.Key))
			}
			_, err := io.ReadAll(params.Body)
			if err != nil {
				t.Errorf("Falha ao ler o corpo: %v", err)
			}
			return &s3.PutObjectOutput{}, nil
		},
	}
		storage.S3Client = mockS3Client
	
		err := RunBackup("host", "user", "password", dbName, "5432", "test-bucket", "us-east-1", "")
		if err != nil {
			t.Fatalf("RunBackup falhou inesperadamente: %v", err)
		}
	
		// Remove as verificações de limpeza para t.TempDir() já que o test harness lida com isso
		// e a limpeza do tempDir interno do RunBackup já é tratada pelo seu defer.
	}
	
	func TestRunBackupDumpFailure(t *testing.T) {
		originalDumpExecCommand := dump.ExecCommand
		originalS3Client := storage.S3Client
		defer func() {
			dump.ExecCommand = originalDumpExecCommand
			storage.S3Client = originalS3Client
			storage.ResetS3ClientOnce()
		}()
	
		// tempDir := t.TempDir() // Removido
		dbName := "test_db"
		timestamp := time.Now().Format("20060102150405")
		expectedS3Key := fmt.Sprintf("%s_%s.sql.gz", dbName, timestamp)
	
		mockDumpExecCommand(t, expectedS3Key, true) // tempDir não passado aqui
	
		mockS3Client := &testutil.MockS3Client{
			PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				t.Error("storage.UploadFile não deve ser chamado se a geração do dump falhar")
				return nil, errors.New("não deve ser chamado")
			},
		}
		storage.S3Client = mockS3Client
	
		err := RunBackup("host", "user", "password", dbName, "5432", "test-bucket", "us-east-1", "")
		if err == nil {
			t.Error("Esperava-se que RunBackup falhasse, mas obteve sucesso")
		}
		if !strings.Contains(err.Error(), "falha ao gerar dump do banco de dados") {
			t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao gerar dump do banco de dados', obteve: %v", err)
		}
	
		// Remove as verificações de limpeza para t.TempDir()
	}
	
	func TestRunBackupUploadFailure(t *testing.T) {
		originalDumpExecCommand := dump.ExecCommand
		originalS3Client := storage.S3Client
		defer func() {
			dump.ExecCommand = originalDumpExecCommand
			storage.S3Client = originalS3Client
			storage.ResetS3ClientOnce()
		}()
	
		// tempDir := t.TempDir() // Removido
		dbName := "test_db"
		timestamp := time.Now().Format("20060102150405")
		expectedS3Key := fmt.Sprintf("%s_%s.sql.gz", dbName, timestamp)
	
		mockDumpExecCommand(t, expectedS3Key, false) // tempDir não passado aqui
	
		mockS3Client := &testutil.MockS3Client{
			PutObjectFunc: func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
				return nil, errors.New("erro de upload S3 mock")
			},
		}
		storage.S3Client = mockS3Client
	
		err := RunBackup("host", "user", "password", dbName, "5432", "test-bucket", "us-east-1", "")
		if err == nil {
			t.Error("Esperava-se que RunBackup falhasse, mas obteve sucesso")
		}
		if !strings.Contains(err.Error(), "falha ao enviar arquivo de dump para o S3") {
			t.Errorf("Esperava que a mensagem de erro contivesse 'falha ao enviar arquivo de dump para o S3', obteve: %v", err)
		}
		// Remove as verificações de limpeza para t.TempDir()
}
