package docstore

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	model "github.com/ruhika006/slatedb-docstore/models"
	"slatedb.io/slatedb-go"
)

type DocStoreHandler struct {
	db *slatedb.DB
}

func NewConnection(db *slatedb.DB) *DocStoreHandler {
	return &DocStoreHandler{
		db: db,
	}
}

func (ds *DocStoreHandler) Put(docID string, body []byte) (uint64, error) {
    metaKey := MetaKey(docID)
    
    metaValue, _ := ds.db.Get([]byte(metaKey))

    latestRev := uint64(0)
    if metaValue != nil {
        var metadata model.Metadata
        if err := json.Unmarshal(metaValue, &metadata); err != nil {
            return 0, fmt.Errorf("corrupt metadata: %w", err)
        }
        latestRev = metadata.LatestRev
    }

    nextRev := latestRev + 1
    timestamp := time.Now().UnixNano()
    revStr := fmt.Sprintf("%020d", nextRev)

    // Prepare Version Record
    versionKey := VersionKeyStr(docID, revStr)
    versionRecord := model.VersionRecord{
        Rev:         nextRev,
        DocID:       docID,
        Body:        body,
        TimestampNs: timestamp,
    }
    versionValue, err := json.Marshal(versionRecord)
    if err != nil {
        return 0, fmt.Errorf("failed to marshal version record: %w", err)
    }

    // Prepare Metadata update
    metadata := model.Metadata{LatestRev: nextRev}
    metaValueBytes, err := json.Marshal(metadata)
    if err != nil {
        return 0, fmt.Errorf("failed to marshal metadata: %w", err)
    }

    // Prepare Timeline entry
    timelineKey := TimelineKey(timestamp, docID, revStr)

	// Atomic batch write to SlateDB
	batch, err := slatedb.NewWriteBatch()
	if err != nil {
		return 0, fmt.Errorf("failed to create batch: %w", err)
	}
	defer batch.Close()

    // 3. Add to batch
    if err := batch.Put([]byte(versionKey), versionValue); err != nil {
        return 0, fmt.Errorf("failed to add version to batch: %w", err)
    }
    if err := batch.Put([]byte(metaKey), metaValueBytes); err != nil {
        return 0, fmt.Errorf("failed to add metadata to batch: %w", err)
    }
    if err := batch.Put([]byte(timelineKey), []byte("{}")); err != nil {
        return 0, fmt.Errorf("failed to add timeline to batch: %w", err)
    }

    // 4. Atomic Write
    if err := ds.db.Write(batch); err != nil {
        return 0, fmt.Errorf("atomic write failed: %w", err)
    }

    return nextRev, nil
}

// Get retrieves the latest version of a document
func (ds *DocStoreHandler) Get(docID string) (*model.VersionRecord, error) {
	// Get metadata to find latest revision
	metaKey := MetaKey(docID)
	metaValue, err := ds.db.Get([]byte(metaKey))
	if err != nil {
		return nil, fmt.Errorf("error reading metadata: %w", err)
	}

	if metaValue == nil {
		return nil, fmt.Errorf("document not found: %s", docID)
	}

	metadata := model.Metadata{}
	if err := json.Unmarshal(metaValue, &metadata); err != nil {
		return nil, fmt.Errorf("error unmarshaling metadata: %w", err)
	}

	// Check if document is deleted
	if metadata.Deleted {
		return nil, fmt.Errorf("document is deleted: %s", docID)
	}

	// Get the latest version
	latestRev := metadata.LatestRev
	versionKey := VersionKey(docID, latestRev)
	versionValue, err := ds.db.Get([]byte(versionKey))
	if err != nil {
		return nil, fmt.Errorf("error reading version: %w", err)
	}

	if versionValue == nil {
		return nil, fmt.Errorf("version not found: %s rev=%d", docID, latestRev)
	}

	versionRecord := model.VersionRecord{}
	if err := json.Unmarshal(versionValue, &versionRecord); err != nil {
		return nil, fmt.Errorf("error unmarshaling version: %w", err)
	}

	return &versionRecord, nil
}

// GetAtRev retrieves a specific revision of a document
func (ds *DocStoreHandler) GetAtRev(docID string, rev uint64) (*model.VersionRecord, error) {
	if rev == 0 {
		return nil, fmt.Errorf("revision must be greater than 0")
	}

	versionKey := VersionKey(docID, rev)
	versionValue, err := ds.db.Get([]byte(versionKey))
	if err != nil {
		return nil, fmt.Errorf("error reading version: %w", err)
	}

	if versionValue == nil {
		return nil, fmt.Errorf("version not found: doc=%s rev=%d", docID, rev)
	}

	versionRecord := model.VersionRecord{}
	if err := json.Unmarshal(versionValue, &versionRecord); err != nil {
		return nil, fmt.Errorf("error unmarshaling version: %w", err)
	}

	return &versionRecord, nil
}

// Delete marks a document as deleted
func (ds *DocStoreHandler) Delete(docID string) (uint64, error) {
	// Get metadata
	metaKey := MetaKey(docID)
	metaValue, err := ds.db.Get([]byte(metaKey))
	if err != nil {
		return 0, fmt.Errorf("error reading metadata: %w", err)
	}

	if metaValue == nil {
		return 0, fmt.Errorf("document not found: %s", docID)
	}

	metadata := model.Metadata{}
	if err := json.Unmarshal(metaValue, &metadata); err != nil {
		return 0, fmt.Errorf("error unmarshaling metadata: %w", err)
	}

	if metadata.Deleted {
		return 0, fmt.Errorf("document already deleted: %s", docID)
	}

	// Update metadata to mark as deleted
	metadata.Deleted = true
	metaValueBytes, err := json.Marshal(metadata)
	if err != nil {
		return 0, fmt.Errorf("error marshaling metadata: %w", err)
	}

	if err := ds.db.Put([]byte(metaKey), metaValueBytes); err != nil {
		return 0, fmt.Errorf("failed to update metadata for deletion: %w", err)
	}

	return metadata.LatestRev, nil
}

// History retrieves all versions of a document
func (ds *DocStoreHandler) History(docID string) ([]*model.VersionRecord, error) {
	// Get metadata to find latest revision
	metaKey := MetaKey(docID)
	metaValue, err := ds.db.Get([]byte(metaKey))
	if err != nil {
		return nil, fmt.Errorf("error reading metadata: %w", err)
	}

	if metaValue == nil {
		return nil, fmt.Errorf("document not found: %s", docID)
	}

	// Scan all versions for this document
	startKey, endKey := VersionScanRange(docID)

	iter, err := ds.db.Scan([]byte(startKey), []byte(endKey))
	if err != nil {
		return nil, fmt.Errorf("error scanning versions: %w", err)
	}
	defer iter.Close()

	var records []*model.VersionRecord

	for {
		kv, err := iter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error iterating versions: %w", err)
		}

		versionRecord := model.VersionRecord{}
		if err := json.Unmarshal(kv.Value, &versionRecord); err != nil {
			continue // Skip malformed records
		}

		records = append(records, &versionRecord)
	}

	return records, nil
}

// // parseBody converts bytes to map, returns raw string if not JSON
// func parseBody(body []byte) map[string]interface{} {
// 	var result map[string]interface{}
// 	err := json.Unmarshal(body, &result)
// 	if err != nil {
// 		// If it's not JSON, return as string
// 		return map[string]interface{}{"raw": string(body)}
// 	}
// 	return result
// }
