package handlers

import (
	"context"
	"fmt"

	"buf.build/go/protovalidate"
	connect_go "connectrpc.com/connect"
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

func (h *DocumentStoreHandler) Put(ctx context.Context, req *connect_go.Request[v1.PutRequest]) (*connect_go.Response[v1.PutResponse], error) {
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	newRev, err := h.db.Put(req.Msg.DocId, req.Msg.Body)
	if err != nil {
		return nil, err
	}

	return &connect_go.Response[v1.PutResponse]{
		Msg: &v1.PutResponse{
			NewRev: newRev,
			DocId:  req.Msg.DocId,
		},
	}, nil
}
