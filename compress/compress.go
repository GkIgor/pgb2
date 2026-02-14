package compress

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func TarGzFile(inputFile, outputDir string) (string, error) {
	info, err := os.Stat(inputFile)

	if err != nil {
		return "", fmt.Errorf("falha ao acessar arquivo de entrada: %w", err)
	}

	if info.IsDir() {
		// Não aceitamos arquivos por enquanto. Caso a comunidade queira fazer backup de um dir, altere aqui.
		return "", fmt.Errorf("o caminho de entrada '%s' é um diretório, mas apenas arquivos são suportados", inputFile)
	}

	outputPath := filepath.Join(
		outputDir,
		fmt.Sprintf("%s.tar.gz",
			filepath.Base(inputFile),
		),
	)

	outFile, err := os.Create(outputPath)

	if err != nil {
		return "", fmt.Errorf("falha ao criar arquivo de saída: %w", err)
	}

	gzipWriter := gzip.NewWriter(outFile)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	header, err := tar.FileInfoHeader(info, "")

	if err != nil {
		return "", err
	}

	header.Name = filepath.Base(inputFile)

	if err := tarWriter.WriteHeader(header); err != nil {
		return "", err
	}

	file, err := os.Open(inputFile)

	if err != nil {
		return "", fmt.Errorf("falha ao abrir o arquivo de entrada: %w", err)
	}

	defer file.Close()

	if _, err := io.Copy(tarWriter, file); err != nil {
		return "", fmt.Errorf("falha ao copiar o conteúdo do arquivo para o tar: %w", err)
	}

	return outputPath, nil
}
