package handlers

import (
	"context"
	"fmt"

	"buf.build/go/protovalidate"
	connect_go "connectrpc.com/connect"
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

func (h *DocumentStoreHandler) Get(ctx context.Context, req *connect_go.Request[v1.GetRequest]) (*connect_go.Response[v1.GetResponse], error) {
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	record, err := h.db.Get(req.Msg.DocId)
	if err != nil {
		return nil, err
	}

	return &connect_go.Response[v1.GetResponse]{
		Msg: &v1.GetResponse{
			Record: record.ToProto(),
		},
	}, nil
}
