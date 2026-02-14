package dump

import (
	"fmt"
	"os" // Adicionado
	"os/exec"
	"path/filepath"
	"pgb2/internal/logutil"
	"strings"
	"time"
)

// ExecCommand é uma variável que contém a função para criar um novo Cmd.
// É usada principalmente para mocking em testes.
var ExecCommand = exec.Command

// GenerateDump executa o comando pg_dump para criar um dump do banco de dados.
// Retorna o caminho para o arquivo de dump e um erro, se houver.
func GenerateDump(host, user, password, dbName, port, tempDir, dumpCommand string) (string, error) {
	timestamp := time.Now().Format("20060102150405")
	dumpFileName := fmt.Sprintf("%s_%s.backup", dbName, timestamp)
	dumpFilePath := filepath.Join(tempDir, dumpFileName)
	logutil.InfoLogger.Printf("Gerando dump para o banco de dados '%s' em '%s'...", dbName, dumpFilePath)

	// Divide o comando customizado em comando e argumentos base (precisei colocar isso, para fazer override do pg_dump)
	commandParts := strings.Fields(dumpCommand)
	command := commandParts[0]
	baseArgs := commandParts[1:]

	// Anexa os argumentos do pg_dump ao comando base
	dumpArgs := append(baseArgs,
		"-h", host,
		"-U", user,
		"-d", dbName,
		"-p", port,
		"-f", dumpFilePath,
		"-Fc",
		"-Z", "9",
	)

	cmd := ExecCommand(command, dumpArgs...)

	env := os.Environ()

	if password != "" {
		// Define a senha como variável de ambiente
		// Necessário para o pg_dump não pedir senha no terminal
		env = append(env, "PGPASSWORD="+password)
	}

	cmd.Env = env

	// Para testes: não execute o comando se a variável de ambiente estiver definida.
	if os.Getenv("GO_TEST_DUMP_NO_EXEC") == "true" {
		// Simula a criação do arquivo que o comando real faria.
		f, err := os.Create(dumpFilePath)

		if err != nil {
			return "", fmt.Errorf("falha ao criar arquivo dummy no modo de teste: %w", err)
		}

		f.Close()

		return dumpFilePath, nil
	}

	output, err := cmd.CombinedOutput()

	if err != nil {
		logutil.ErrorLogger.Printf("O comando dump falhou: %s\nSaída: %s", err, output)
		return "", fmt.Errorf("falha ao gerar dump: %w, saída: %s", err, output)
	}

	logutil.InfoLogger.Printf("Dump gerado com sucesso em '%s'.", dumpFilePath)

	return dumpFilePath, nil
}
