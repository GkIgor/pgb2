package backup

import (
	"fmt"
	"os"
	"pgb2/internal/compress"
	"pgb2/internal/dump"
	"pgb2/internal/logutil"
	"pgb2/internal/storage"
)

// generateDumpFunc é uma variável de função para permitir o mocking de dump.GenerateDump.
var generateDumpFunc = dump.GenerateDump
var generateTarGzFileFunc = compress.TarGzFile

func RunBackup(host, user, password, dbName, port, s3Bucket, s3Region, endpointURL, dumpCommand string) error {
	logutil.InfoLogger.Printf("Iniciando o backup para o banco de dados '%s' no host '%s'...", dbName, host)

	tempDir, err := os.MkdirTemp("", "pgb2-dump-")

	if err != nil {
		return fmt.Errorf("falha ao criar diretório temporário: %w", err)
	}

	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			logutil.ErrorLogger.Printf("Falha ao remover diretório temporário '%s': %v", tempDir, err)
		} else {
			logutil.InfoLogger.Printf("Diretório temporário '%s' removido com sucesso.", tempDir)
		}
	}()

	dumpFile, err := generateDumpFunc(host, user, password, dbName, port, tempDir, dumpCommand)

	if err != nil {
		return fmt.Errorf("falha ao gerar dump do banco de dados: %w", err)
	}

	logutil.InfoLogger.Printf("Iniciando compactação do arquivo de backup")

	tarGzPath, err := generateTarGzFileFunc(dumpFile, tempDir)

	if err != nil {
		return fmt.Errorf("falha ao compactar arquivo de dump: %w", err)
	}

	logutil.InfoLogger.Printf("Backup compactado gerado em: %s", tarGzPath)

	logutil.InfoLogger.Printf("Enviando dump compactado '%s' para o bucket S3 '%s' na região '%s'...", tarGzPath, s3Bucket, s3Region)

	err = storage.UploadFile(tarGzPath, s3Bucket, s3Region, endpointURL)

	if err != nil {
		return fmt.Errorf("falha ao enviar arquivo de dump para o S3: %w", err)
	}

	logutil.InfoLogger.Println("Upload para o S3 concluído com sucesso.")
	logutil.InfoLogger.Println("Processo de backup finalizado.")

	return nil
}
