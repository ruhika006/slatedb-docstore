# SlateDB DocStore

A versioned document store built on top of [SlateDB](https://slatedb.io/), providing document CRUD operations with full revision history. Supports both local storage and AWS S3 as the backend.

## Features

- **Document versioning** - Every update creates a new revision
- **Revision history** - Retrieve any previous version of a document
- **Soft deletes** - Documents are marked as deleted, preserving history
- **S3 backend** - Durable cloud storage with local caching
- **CLI interface** - Simple command-line tool for document operations

## Prerequisites

- **Go 1.25+**
- **SlateDB native library** - Build from source:
  ```bash
  cd /path/to/slatedb
  cargo build --release
  ```

- **S3 bucket created in your region**

- **.env** :
  - Fill in the .env as per the .env.example

## Configuration

The Makefile exports required environment variables:

| Variable | Description |
|----------|-------------|
| `SLATEDB_PATH` | Path to SlateDB native library |
| `SLATEDB_S3_URL` | S3 bucket URL (e.g., `s3://mybucket/`) |
| `AWS_REGION` | AWS region (e.g., `ap-south-1`) |
| `AWS_BUCKET` | S3 bucket name |
| `LOCAL_PATH` | Local cache directory |
| `LD_LIBRARY_PATH` | Path to SlateDB shared library |

## Quick Start

### 1. Build the CLI

```bash
make build-cli
```

### 2. Store a document

```bash
make put
# Or directly:
./bin/docstore put --doc-id "user:123" --body '{"name":"Jonathan","age":30}'
```

### 3. Retrieve a document

```bash
make get
# Or directly:
./bin/docstore get --doc-id "user:123"
```

### 4. Update a document (creates new revision)

```bash
make put2
# Or directly:
./bin/docstore put --doc-id "user:123" --body '{"name":"Jonathan","age":33}'
```

### 5. View revision history

```bash
make history
# Or directly:
./bin/docstore history --doc-id "user:123"
```

### 6. Get a specific revision

```bash
make get-at-rev
# Or directly:
./bin/docstore get-at-rev --doc-id "user:123" --rev 2
```

### 7. Delete a document

```bash
make delete
# Or directly:
./bin/docstore delete --doc-id "user:123"
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make run` | Run the main server |
| `make build-cli` | Build the CLI binary to `bin/docstore` |
| `make put` | Store a sample document |
| `make put2` | Update the sample document |
| `make get` | Retrieve the latest version |
| `make get-at-rev` | Get document at revision 2 |
| `make history` | Show all revisions |
| `make delete` | Soft-delete the document |

## CLI Commands

```bash
docstore put --doc-id <id> --body '<json>'    # Store/update a document
docstore get --doc-id <id>                     # Get latest version
docstore get-at-rev --doc-id <id> --rev <n>   # Get specific revision
docstore history --doc-id <id>                 # List all revisions
docstore delete --doc-id <id>                  # Soft-delete document
```

## Architecture

```
┌─────────────┐     ┌──────────────┐     ┌─────────┐
│   CLI/API   │────▶│  DocStore    │────▶│ SlateDB │────▶ S3
│  (Handlers) │     │  (Business)  │     │  (KV)   │
└─────────────┘     └──────────────┘     └─────────┘
```

- **Handlers** - Transport layer (CLI commands)
- **DocStore API** - Business logic for versioned documents
- **SlateDB** - Embedded key-value store with S3 durability

## Data Model

Documents are stored with the following key structure:

- `doc/{docID}/meta` - Metadata (latest revision, deleted flag)
- `doc/{docID}/v/{rev}` - Version records (body, timestamp)
- `timeline/tx/{timestamp}/{docID}/{rev}` - Timeline entrie