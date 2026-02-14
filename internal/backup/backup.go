package backup

import (
	"fmt"
	"os"
	"pgb2/internal/dump"
	"pgb2/internal/logutil"
	"pgb2/internal/storage"
)

func RunBackup(host, user, password, dbName, port, s3Bucket, s3Region, endpointURL string) error {
	logutil.InfoLogger.Printf("Iniciando o backup para o banco de dados '%s' no host '%s'...", dbName, host)

	// Cria um diretório temporário para o arquivo de dump
	tempDir, err := os.MkdirTemp("", "pgb2-dump-")

	if err != nil {
		return fmt.Errorf("falha ao criar diretório temporário: %w", err)
	}

	// Isso roda no final da função para garantir a limpeza
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			logutil.ErrorLogger.Printf("Falha ao remover diretório temporário '%s': %v", tempDir, err)
		} else {
			logutil.InfoLogger.Printf("Diretório temporário '%s' removido com sucesso.", tempDir)
		}
	}()

	dumpFile, err := dump.GenerateDump(host, user, password, dbName, port, tempDir)

	if err != nil {
		return fmt.Errorf("falha ao gerar dump do banco de dados: %w", err)
	}

	// dumpFile agora é o caminho completo, não apenas um nome de arquivo.

	logutil.InfoLogger.Printf("Enviando dump compactado '%s' para o bucket S3 '%s' na região '%s'...", dumpFile, s3Bucket, s3Region)

	err = storage.UploadFile(dumpFile, s3Bucket, s3Region, endpointURL) // Adicionado endpointURL

	if err != nil {
		return fmt.Errorf("falha ao enviar arquivo de dump para o S3: %w", err)
	}

	logutil.InfoLogger.Println("Upload para o S3 concluído com sucesso.")

	logutil.InfoLogger.Println("Processo de backup finalizado.")

	return nil
}
