package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ruhika006/slatedb-docstore/docstore"
	"github.com/ruhika006/slatedb-docstore/handlers"
	"github.com/spf13/cobra"
	"slatedb.io/slatedb-go"
)

var (
	docStore *docstore.DocStoreHandler
	handler  *handlers.DocumentStoreHandler
)

var rootCmd = &cobra.Command{
	Use:   "docstore",
	Short: "DocumentStore CLI - manage documents with versioning",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Get config
		dbPath := os.Getenv("SLATEDB_PATH")
		s3URL := os.Getenv("SLATEDB_S3_URL")

		if dbPath == "" {
			dbPath = "/tmp/cache"
		}

		// Open database - only use S3 if URL is provided
		var db *slatedb.DB
		var err error

		if s3URL != "" {
			db, err = slatedb.Open(dbPath, slatedb.WithUrl[slatedb.DbConfig](s3URL))
		} else {
			// Local-only mode
			db, err = slatedb.Open(dbPath)
		}

		if err != nil {
			return fmt.Errorf("failed to open database at %s: %w", dbPath, err)
		}

		// Initialize docstore and handler
		docStore = docstore.NewConnection(db)
		handler = handlers.NewDocumentStoreHandler(docStore)

		return nil
	},
}

var putCmd = &cobra.Command{
	Use:   "put",
	Short: "Store a document",
	RunE: func(cmd *cobra.Command, args []string) error {
		docID, _ := cmd.Flags().GetString("doc-id")
		body, _ := cmd.Flags().GetString("body")

		if docID == "" || body == "" {
			return fmt.Errorf("both --doc-id and --body flags are required")
		}

		newRev, err := docStore.Put(docID, []byte(body))
		if err != nil {
			return fmt.Errorf("failed to put document: %w", err)
		}

		fmt.Printf("✓ Created document: %s (rev: %d)\n", docID, newRev)
		return nil
	},
}

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Retrieve a document",
	RunE: func(cmd *cobra.Command, args []string) error {
		docID, _ := cmd.Flags().GetString("doc-id")

		if docID == "" {
			return fmt.Errorf("--doc-id flag is required")
		}

		record, err := docStore.Get(docID)
		if err != nil {
			return fmt.Errorf("failed to get document: %w", err)
		}

		if record.Deleted {
			fmt.Printf("Document %s has been deleted (rev: %d)\n", record.DocID, record.Rev)
		} else {
			fmt.Printf("Document ID: %s\n", record.DocID)
			fmt.Printf("Revision: %d\n", record.Rev)
			body, _ := json.MarshalIndent(record.Body, "", "  ")
			fmt.Printf("Body: %s\n", string(body))
			fmt.Printf("Timestamp: %d\n", record.TimestampNs)
		}
		return nil
	},
}

var getAtRevCmd = &cobra.Command{
	Use:   "get-at-rev",
	Short: "Retrieve a document at a specific revision",
	RunE: func(cmd *cobra.Command, args []string) error {
		docID, _ := cmd.Flags().GetString("doc-id")
		rev, _ := cmd.Flags().GetUint64("rev")

		if docID == "" || rev == 0 {
			return fmt.Errorf("both --doc-id and --rev flags are required")
		}

		record, err := docStore.GetAtRev(docID, rev)
		if err != nil {
			return fmt.Errorf("failed to get document at revision: %w", err)
		}

		fmt.Printf("Document ID: %s\n", record.DocID)
		fmt.Printf("Revision: %d\n", record.Rev)
		body, _ := json.MarshalIndent(record.Body, "", "  ")
		fmt.Printf("Body: %s\n", string(body))
		fmt.Printf("Timestamp: %d\n", record.TimestampNs)
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a document",
	RunE: func(cmd *cobra.Command, args []string) error {
		docID, _ := cmd.Flags().GetString("doc-id")

		if docID == "" {
			return fmt.Errorf("--doc-id flag is required")
		}

		newRev, err := docStore.Delete(docID)
		if err != nil {
			return fmt.Errorf("failed to delete document: %w", err)
		}

		fmt.Printf("✓ Deleted document: %s (new rev: %d)\n", docID, newRev)
		return nil
	},
}

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Get version history of a document",
	RunE: func(cmd *cobra.Command, args []string) error {
		docID, _ := cmd.Flags().GetString("doc-id")

		if docID == "" {
			return fmt.Errorf("--doc-id flag is required")
		}

		records, err := docStore.History(docID)
		if err != nil {
			return fmt.Errorf("failed to get history: %w", err)
		}

		fmt.Printf("History for document: %s\n", docID)
		for _, record := range records {
			body, _ := json.Marshal(record.Body)
			fmt.Printf("  Rev %d: %s (ts: %d)\n", record.Rev, string(body), record.TimestampNs)
			if record.Deleted {
				fmt.Println("    [DELETED]")
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(putCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(getAtRevCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(historyCmd)

	// Put command flags
	putCmd.Flags().StringP("doc-id", "d", "", "Document ID (required)")
	putCmd.Flags().StringP("body", "b", "", "Document body/content (required)")

	// Get command flags
	getCmd.Flags().StringP("doc-id", "d", "", "Document ID (required)")

	// GetAtRev command flags
	getAtRevCmd.Flags().StringP("doc-id", "d", "", "Document ID (required)")
	getAtRevCmd.Flags().Uint64P("rev", "r", 0, "Revision number (required)")

	// Delete command flags
	deleteCmd.Flags().StringP("doc-id", "d", "", "Document ID (required)")

	// History command flags
	historyCmd.Flags().StringP("doc-id", "d", "", "Document ID (required)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
