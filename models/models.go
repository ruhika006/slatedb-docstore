package model

import (
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

type VersionRecord struct {
	Rev        uint64                 `json:"rev"`
	DocID      string                 `json:"doc_id"`
	Body       	[]byte 				   `json:"body"`
	TimestampNs int64                 `json:"timestamp_ns"`
	Deleted    bool                   `json:"deleted"`
}

type Metadata struct {
	LatestRev uint64 `json:"latest_rev"`
	Deleted   bool   `json:"deleted"`
}

// ToProto converts VersionRecord to ValueRecord proto message
func (vr *VersionRecord) ToProto() *v1.ValueRecord {
	return &v1.ValueRecord{
		Rev:         vr.Rev,
		DocId:       vr.DocID,
		Body:        vr.Body,
		TimestampNs: vr.TimestampNs,
		Deleted:     vr.Deleted,
	}
}

// func marshalBody(body map[string]interface{}) ([]byte, error) {
// 	if body == nil {
// 		return []byte{}, nil
// 	}
// 	data, err := json.Marshal(body)
// 	return data, err
// }
