package database

import (
	"context"
	"log"
	"sync"

	"network-monitor/db"
)

type PrismaClient = db.PrismaClient

var (
	clientInstance *db.PrismaClient
	once           sync.Once
)

// GetDBClient retorna uma instância singleton do cliente Prisma
func GetDBClient() *db.PrismaClient {
	once.Do(func() {
		clientInstance = db.NewClient()
		if err := clientInstance.Connect(); err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
	})

	return clientInstance
}

// SaveNetworkStatus salva o status da rede local e internet no banco de dados
func SaveNetworkStatus(isLocalActive, isInternetActive bool) {
	client := GetDBClient()

	_, err := client.NetworkStatus.CreateOne(
		db.NetworkStatus.IsLocalActive.Set(isLocalActive),
		db.NetworkStatus.IsInternetActive.Set(isInternetActive),
	).Exec(context.Background())

	if err != nil {
		log.Printf("Failed to save network status: %v", err)
	}
}

// CloseDBClient fecha a conexão com o banco de dados (chamado ao encerrar a aplicação)
func CloseDBClient() {
	if clientInstance != nil {
		if err := clientInstance.Disconnect(); err != nil {
			log.Printf("Failed to disconnect from database: %v", err)
		}
	}
}
