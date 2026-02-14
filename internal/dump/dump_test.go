package dump

import (
	"os/exec"
	"reflect"
	"testing"
)

func TestGenerateDumpArgumentConstruction(t *testing.T) {
	// Define a variável de ambiente para pular a execução do comando.
	t.Setenv("GO_TEST_DUMP_NO_EXEC", "true")

	var capturedCommand string
	var capturedArgs []string

	originalExecCommand := ExecCommand
	defer func() { ExecCommand = originalExecCommand }()

	// Mock simples que apenas captura os argumentos.
	ExecCommand = func(name string, arg ...string) *exec.Cmd {
		capturedCommand = name
		capturedArgs = arg
		return &exec.Cmd{} // Retorna um Cmd vazio, não será usado.
	}

	// --- Cenário 1: Comando Padrão ---
	t.Run("Default pg_dump command", func(t *testing.T) {
		tempDir := t.TempDir()
		dumpFilePath, err := GenerateDump("test_host", "user", "pw", "db", "5432", tempDir, "pg_dump")
		if err != nil {
			t.Fatalf("GenerateDump retornou um erro inesperado: %v", err)
		}

		if capturedCommand != "pg_dump" {
			t.Errorf("Comando esperado 'pg_dump', obteve '%s'", capturedCommand)
		}

		expectedArgs := []string{
			"-h", "test_host",
			"-U", "user",
			"-d", "db",
			"-p", "5432",
			"-f", dumpFilePath,
			"-Fc",
			"-Z", "9",
		}

		if !reflect.DeepEqual(capturedArgs, expectedArgs) {
			t.Errorf("Argumentos incorretos para pg_dump. \nObteve:  %#v\nEsperado: %#v", capturedArgs, expectedArgs)
		}
	})

	// --- Cenário 2: Comando Customizado ---
	t.Run("Custom docker command", func(t *testing.T) {
		tempDir := t.TempDir()
		dumpFilePath, err := GenerateDump("test_host", "user", "pw", "db", "5432", tempDir, "docker exec postgres pg_dump")
		if err != nil {
			t.Fatalf("GenerateDump retornou um erro inesperado: %v", err)
		}

		if capturedCommand != "docker" {
			t.Errorf("Comando esperado 'docker', obteve '%s'", capturedCommand)
		}

		expectedArgs := []string{
			"exec", "postgres", "pg_dump",
			"-h", "test_host",
			"-U", "user",
			"-d", "db",
			"-p", "5432",
			"-f", dumpFilePath,
			"-Fc",
			"-Z", "9",
		}

		if !reflect.DeepEqual(capturedArgs, expectedArgs) {
			t.Errorf("Argumentos incorretos para o comando customizado. \nObteve:  %#v\nEsperado: %#v", capturedArgs, expectedArgs)
		}
	})
}
