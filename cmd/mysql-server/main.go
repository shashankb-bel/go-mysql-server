
package main

import (
	"fmt"
	"log"
	"os"

	sqle "github.com/dolthub/go-mysql-server"
	"github.com/dolthub/go-mysql-server/memory"
	"github.com/dolthub/go-mysql-server/server"
	"github.com/dolthub/go-mysql-server/sql"
	"github.com/dolthub/go-mysql-server/sql/analyzer"
	"github.com/dolthub/go-mysql-server/sql/variables"
)

func main() {
	host := os.Getenv("MYSQL_HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	port := os.Getenv("MYSQL_PORT")
	if port == "" {
		port = "3306"
	}

	vars := variables.NewEngineVariables()

	// Initialize the in-memory database.
	db := memory.NewDatabase("mydb")
	provider := memory.NewDBProvider(db)

	// Initialize the SQL engine.
	engine := sqle.New(
		analyzer.NewDefault(provider),
		&sqle.Config{
			EngineVariables: vars,
		},
	)

	// Configure the MySQL wire-protocol server.
	config := server.Config{
		Protocol: "tcp",
		Address:  fmt.Sprintf("%s:%s", host, port),
	}

	// Initialize the MySQL server.
	mysqlServer, err := server.NewServer(
		config,
		engine,
		sql.ContextFactoryWithVariables(vars),
		memory.NewSessionBuilderWithVariables(provider, vars),
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to initialize MySQL server: %v", err)
	}

	log.Printf("MySQL server listening on %s:%s", host, port)

	if err := mysqlServer.Start(); err != nil {
		log.Fatalf("MySQL server stopped: %v", err)
	}
}
