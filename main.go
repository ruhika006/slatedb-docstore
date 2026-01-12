package main

import (
	"fmt"
	"log"

	"github.com/kelseyhightower/envconfig"
	"github.com/ruhika006/slatedb-docstore/docstore"
	"github.com/ruhika006/slatedb-docstore/handlers"
	"slatedb.io/slatedb-go"
)

type config struct {
	SlateDBPath string `envconfig:"SLATEDB_PATH" required:"false" default:"/tmp/cache"`
	S3   string `envconfig:"SLATEDB_S3_URL" required:"false" default:"s3://slatedb12/"`
}

func main() {
	// Load config from environment variables
	var cfg config
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatalf("failed to process environment variables: %v", err)
	}

	fmt.Println("S3 URL:", cfg.S3)
	fmt.Println("SlateDB Path:", cfg.SlateDBPath)

	// Open database using local path for now
	db, err := slatedb.Open(cfg.SlateDBPath, slatedb.WithUrl[slatedb.DbConfig](cfg.S3))
    if err != nil {
        log.Fatalf("internal error: %v", err)
    }
    defer db.Close()

	fmt.Println("Database connected successfully")

	// Create docstore instance (business logic layer)
	docStore := docstore.NewConnection(db)
	
	// Create handlers with docstore instance (transport layer)
	_ = handlers.NewDocumentStoreHandler(docStore)
	
}

