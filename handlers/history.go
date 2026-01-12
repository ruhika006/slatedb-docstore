package handlers

import (
	"context"
	"fmt"

	"buf.build/go/protovalidate"
	connect_go "connectrpc.com/connect"
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

func (h *DocumentStoreHandler) History(ctx context.Context, req *connect_go.Request[v1.HistoryRequest]) (*connect_go.Response[v1.HistoryResponse], error) {
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	records, err := h.db.History(req.Msg.DocId)
	if err != nil {
		return nil, err
	}

	protoRecords := make([]*v1.ValueRecord, len(records))
	for i, record := range records {
		protoRecords[i] = record.ToProto()
	}

	return &connect_go.Response[v1.HistoryResponse]{
		Msg: &v1.HistoryResponse{
			Records: protoRecords,
		},
	}, nil
}
