package cmd

import (
	"pgb2/internal/backup"
	"pgb2/internal/logutil"

	"github.com/spf13/cobra"
)

var (
	dbHost      string
	dbUser      string
	dbPassword  string
	dbName      string
	port        string
	s3Bucket    string
	s3Region    string
	endpointURL string // Adicionado
)

var rootCmd = &cobra.Command{
	Use:   "pgb2",
	Short: "pgb2 é uma ferramenta de backup para PostgreSQL",
	Long: `pgb2 é uma ferramenta de linha de comando escrita em Go que
             ajuda a fazer backup de seus bancos de dados PostgreSQL e
             enviá-los para um armazenamento compatível com S3.`,
	Run: func(cmd *cobra.Command, args []string) {
		logutil.InfoLogger.Println("Iniciando o processo de backup pgb2...")

		err := backup.RunBackup(dbHost, dbUser, dbPassword, dbName, port, s3Bucket, s3Region, endpointURL) // Adicionado endpointURL

		if err != nil {
			logutil.ErrorLogger.Fatalf("O processo de backup falhou: %v", err)
		}

		logutil.InfoLogger.Println("Processo de backup pgb2 concluído com sucesso!")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		logutil.ErrorLogger.Fatalf("Erro ao executar CLI: %s\n", err)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dbHost, "host", "H", "localhost", "Host do banco de dados PostgreSQL")

	rootCmd.PersistentFlags().StringVarP(&dbUser, "user", "U", "postgres", "Nome de usuário do PostgreSQL")

	rootCmd.PersistentFlags().StringVarP(&dbPassword, "password", "P", "", "Senha do PostgreSQL")

	rootCmd.PersistentFlags().StringVarP(&dbName, "database", "D", "", "Nome do banco de dados PostgreSQL para backup")
	rootCmd.MarkPersistentFlagRequired("database")

	rootCmd.PersistentFlags().StringVarP(&s3Bucket, "bucket", "b", "", "Nome do bucket S3")
	rootCmd.MarkPersistentFlagRequired("bucket")

	rootCmd.PersistentFlags().StringVarP(&s3Region, "region", "r", "", "Região S3")
	rootCmd.MarkPersistentFlagRequired("region")

	rootCmd.PersistentFlags().StringVarP(&port, "port", "p", "5432", "Porta do banco de dados PostgreSQL")
	rootCmd.MarkPersistentFlagRequired("port")

	// Nova flag para endpoint S3 compatível
	rootCmd.PersistentFlags().StringVar(&endpointURL, "endpoint-url", "", "URL de endpoint customizada para armazenamento compatível com S3 (ex: Backblaze, MinIO)")
}
