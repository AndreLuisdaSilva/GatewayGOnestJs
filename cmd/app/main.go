package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/AndreLuisdaSilva/Gatewaypagamento/internal/web/server"
	"github.com/joho/godotenv"
	"github.com/AndreLuisdaSilva/Gatewaypagamento/internal/repository"
	"github.com/AndreLuisdaSilva/Gatewaypagamento/internal/service"
	_ "github.com/lib/pq"
)

// getEnv retorna variável de ambiente ou valor padrão se não definida
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main()  {
	if err := godotenv.Load("/home/user/gatewaypagar/.env"); err != nil {
		log.Fatal("Erro load env")
	}

	// Configura conexão com PostgreSQL usando variáveis de ambiente
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "db"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "gateway"),
		getEnv("DB_SSL_MODE", "disable"),
	)

	// Inicializa conexão com o banco
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
	defer db.Close()

	// Inicializa camadas da aplicação (repository -> service -> server)
	accountRepository := repository.NewAccountRepository(db)
	accountService := service.NewAccountService(accountRepository)

	invoiceRepository := repository.NewInvoiceRepository(db)
	invoiceService := service.NewInvoiceService(invoiceRepository, *accountService)

	// Configura e inicia o servidor HTTP
	port := getEnv("HTTP_PORT", "8080")
	srv := server.NewServer(accountService, invoiceService, port)
	srv.ConfigureRoutes()

	if err := srv.Start(); err != nil {
		log.Fatal("Error starting server: ", err)
	}
}