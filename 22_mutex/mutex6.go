package main

import (
	"fmt"
	"sync"
	"time"
)

// Pattern 3: Once.Do for Initialization

type DatabaseConnection struct {
	connected bool
}

var (
	db     *DatabaseConnection
	dbOnce sync.Once // Ensures initialization happens only once
)

func GetDatabaseConnection() *DatabaseConnection {
	dbOnce.Do(func() {
		fmt.Println("Initializing database connection...")
		db = &DatabaseConnection{connected: true}
		// Simulate expensive initialization
		time.Sleep(100 * time.Millisecond)
		fmt.Println("Database connection initialized")
	})
	return db
}

type ConfigManager struct {
	config map[string]string
	once   sync.Once
}

func (cm *ConfigManager) LoadConfig() {
	cm.once.Do(func() {
		fmt.Println("Loading configuration...")
		cm.config = make(map[string]string)
		cm.config["host"] = "localhost"
		cm.config["port"] = "8080"
		cm.config["timeout"] = "30s"
		time.Sleep(50 * time.Millisecond)
		fmt.Println("Configuration loaded")
	})
}

func (cm *ConfigManager) Get(key string) string {
	cm.LoadConfig() // Will only load once
	return cm.config[key]
}

func main() {
	var wg sync.WaitGroup

	// Multiple goroutines trying to get database connection
	fmt.Println("Getting database connection:")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			conn := GetDatabaseConnection()
			fmt.Printf("Goroutine %d got connection (connected: %v)\n",
				id, conn.connected)
		}(i)
	}

	wg.Wait()

	// Config manager example
	fmt.Println("\nGetting configuration:")
	manager := &ConfigManager{}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			port := manager.Get("port")
			fmt.Printf("Goroutine %d got port: %s\n", id, port)
		}(i)
	}

	wg.Wait()
}
