package dump

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"pgb2/internal/logutil"
	"time"
)

// ExecCommand é uma variável que contém a função para criar um novo Cmd.
// É usada principalmente para mocking em testes.
var ExecCommand = exec.Command

// GenerateDump executa o comando pg_dump para criar um dump do banco de dados.
// Retorna o caminho para o arquivo de dump e um erro, se houver.
func GenerateDump(host, user, password, dbName, port, tempDir string) (string, error) {
	timestamp := time.Now().Format("20060102150405")
	dumpFileName := fmt.Sprintf("%s_%s.sql.gz", dbName, timestamp) // Sufixo .gz por causa de -Z 9
	dumpFilePath := filepath.Join(tempDir, dumpFileName)
	logutil.InfoLogger.Printf("Gerando dump para o banco de dados '%s' em '%s'...", dbName, dumpFilePath)

	cmd := ExecCommand("pg_dump", // Usa a variável exportada aqui
		"-h", host,
		"-U", user,
		"-d", dbName,
		"-p", port,
		"-f", dumpFilePath, // Usa o caminho completo aqui
		"-Fc",     // Formato customizado
		"-Z", "9", // Compressão máxima
	)

	// Define a senha como variável de ambiente
	cmd.Env = append(cmd.Env, fmt.Sprintf("PGPASSWORD=%s", password))

	output, err := cmd.CombinedOutput()

	if err != nil {
		logutil.ErrorLogger.Printf("O comando pg_dump falhou: %s\nSaída: %s", err, output)
		return "", fmt.Errorf("falha ao gerar dump: %w, saída: %s", err, output)
	}

	logutil.InfoLogger.Printf("Dump gerado com sucesso em '%s'.", dumpFilePath)

	return dumpFilePath, nil
}
