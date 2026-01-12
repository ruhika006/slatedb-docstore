package handlers

import (
	"context"
	"fmt"

	"buf.build/go/protovalidate"
	connect_go "connectrpc.com/connect"
	v1 "github.com/ruhika006/slatedb-docstore/gen/api/v1"
)

func (h *DocumentStoreHandler) Delete(ctx context.Context, req *connect_go.Request[v1.DeleteRequest]) (*connect_go.Response[v1.DeleteResponse], error) {
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	newRev, err := h.db.Delete(req.Msg.DocId)
	if err != nil {
		return nil, err
	}

	return &connect_go.Response[v1.DeleteResponse]{
		Msg: &v1.DeleteResponse{
			NewRev: newRev,
		},
	}, nil
}
