package dump

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"pgb2/internal/logutil"
	"strings"
	"testing"
	"time"
)

func TestGenerateDump(t *testing.T) {
	// Mock da função exec.Command
	originalExecCommand := ExecCommand // Armazena o original
	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		args := []string{"-test.run=TestHelperProcess", "--", name}
		args = append(args, arg...)
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = []string{"GO_TEST_HELPER_PROCESS=1", "PGPASSWORD=test_password"}
		return cmd
	}
	defer func() { ExecCommand = originalExecCommand }() // Restaura o original

	host := "test_host"
	user := "test_user"
	password := "test_password"
	dbName := "test_db"
	port := "5432"
	tempDir := t.TempDir() // Cria um diretório temporário para este teste

	dumpFilePath, err := GenerateDump(host, user, password, dbName, port, tempDir) // Passa tempDir
	if err != nil {
		t.Fatalf("GenerateDump falhou: %v", err)
	}

	// Verifica o formato e o timestamp do nome do arquivo
	_, dumpFileName := filepath.Split(dumpFilePath) // Obtém o nome do arquivo do caminho completo
	expectedSuffix := ".sql.gz"
	if !strings.HasPrefix(dumpFileName, dbName+"_") {
		t.Errorf("Esperava que o nome do arquivo de dump começasse com '%s_', obteve '%s'", dbName, dumpFileName)
	}
	if !strings.HasSuffix(dumpFileName, expectedSuffix) {
		t.Errorf("Esperava que o nome do arquivo de dump terminasse com '%s', obteve '%s'", expectedSuffix, dumpFileName)
	}

	// Extrai a parte do timestamp: remove o prefixo (dbName_) e o sufixo (.sql.gz)
	prefixLen := len(dbName) + 1 // para dbName_
	suffixLen := len(expectedSuffix)
	if len(dumpFileName) < prefixLen+suffixLen {
		t.Errorf("O nome do arquivo de dump '%s' é muito curto para conter timestamp", dumpFileName)
	}
	timestampPart := dumpFileName[prefixLen : len(dumpFileName)-suffixLen]

	_, err = time.Parse("20060102150405", timestampPart)
	if err != nil {
		t.Errorf("Esperava que a parte do timestamp '%s' estivesse no formato 'YYYYMMDDHHMMSS', obteve erro: %v", timestampPart, err)
	}

	// O helper de teste cria um arquivo dummy, devemos removê-lo.
	os.Remove(dumpFilePath) // Remove usando o caminho completo
}

// TestHelperProcess não é um teste real. É um helper para TestGenerateDump.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_TEST_HELPER_PROCESS") != "1" {
		return
	}
	defer os.Exit(0)

	args := os.Args
	for len(args) > 0 {
		if args[0] == "--" {
			args = args[1:]
			break
		}
		args = args[1:]
	}
	if len(args) == 0 {
		logutil.ErrorLogger.Println("Nenhum comando")
		os.Exit(1)
	}

	cmd := args[0]
	switch cmd {
	case "pg_dump":
		// Define argumentos fixos esperados (excluindo -f e seu valor)
		expectedFixedArgs := []string{
			"-h", "test_host",
			"-U", "test_user",
			"-d", "test_db",
			"-p", "5432",
			"-Fc",
			"-Z", "9",
		}

		actualArgsPassed := args[1:] // Exclui "pg_dump" em si

		// Encontra o índice de "-f" e o nome do arquivo
		fIndex := -1
		dumpFilePath := ""
		for i := 0; i < len(actualArgsPassed); i++ {
			if actualArgsPassed[i] == "-f" {
				fIndex = i
				if i+1 < len(actualArgsPassed) {
					dumpFilePath = actualArgsPassed[i+1] // Captura o caminho completo
				}
				break
			}
		}

		if fIndex == -1 || dumpFilePath == "" {
			logutil.ErrorLogger.Printf("pg_dump não foi chamado com '-f' ou um nome de arquivo. Argumentos reais: %v", actualArgsPassed)
			os.Exit(1)
		}

		// Constrói os argumentos para comparação removendo -f e o nome do arquivo
		var actualArgsToCompare []string
		for i, arg := range actualArgsPassed {
			if i == fIndex || i == fIndex+1 {
				continue
			}
			actualArgsToCompare = append(actualArgsToCompare, arg)
		}

		if len(actualArgsToCompare) != len(expectedFixedArgs) {
			logutil.ErrorLogger.Printf("pg_dump chamado com número incorreto de argumentos fixos. Obteve: %v, Esperado: %v", actualArgsToCompare, expectedFixedArgs)
			os.Exit(1)
		}

		for i := range expectedFixedArgs {
			if expectedFixedArgs[i] != actualArgsToCompare[i] {
				logutil.ErrorLogger.Printf("pg_dump chamado com argumento fixo incorreto no índice %d. Obteve: %s, Esperado: %s", i, actualArgsToCompare[i], expectedFixedArgs[i])
				os.Exit(1)
			}
		}

		// Verifica se a variável de ambiente PGPASSWORD está definida
		if os.Getenv("PGPASSWORD") != "test_password" {
			logutil.ErrorLogger.Printf("A variável de ambiente PGPASSWORD não está definida corretamente na chamada pg_dump")
			os.Exit(1)
		}

		// Cria um arquivo dummy para simular o comportamento do pg_dump
		// Garante que o diretório exista antes de criar o arquivo
		err := os.MkdirAll(filepath.Dir(dumpFilePath), 0755)
		if err != nil {
			logutil.ErrorLogger.Printf("Falha ao criar o diretório do arquivo dummy de dump: %v", err)
			os.Exit(1)
		}
		f, err := os.Create(dumpFilePath) // Cria no caminho completo
		if err != nil {
			logutil.ErrorLogger.Printf("Falha ao criar arquivo dummy de dump: %v", err)
			os.Exit(1)
		}
		f.Close()

		// Simula a escrita da saída para stdout (embora pg_dump -f escreva para o arquivo)
		fmt.Print("pg_dump bem-sucedido")
	default:
		logutil.ErrorLogger.Printf("Comando desconhecido: %s\n", cmd)
		os.Exit(1)
	}
}
