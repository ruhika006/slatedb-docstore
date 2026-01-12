package handlers

import (
	"context"
	"fmt"

	"buf.build/go/protovalidate"
	connect_go "connectrpc.com/connect"
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

func (h *DocumentStoreHandler) GetAtRev(ctx context.Context, req *connect_go.Request[v1.GetAtRevRequest]) (*connect_go.Response[v1.GetAtRevResponse], error) {
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	record, err := h.db.GetAtRev(req.Msg.DocId, req.Msg.Rev)
	if err != nil {
		return nil, err
	}

	return &connect_go.Response[v1.GetAtRevResponse]{
		Msg: &v1.GetAtRevResponse{
			Record: record.ToProto(),
		},
	}, nil
}
