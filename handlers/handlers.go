package handlers

import (
	"github.com/ruhika006/slatedb-docstore/docstore"
)

type DocumentStoreHandler struct {
	db *docstore.DocStoreHandler
}

func NewDocumentStoreHandler(store *docstore.DocStoreHandler) *DocumentStoreHandler {
	return &DocumentStoreHandler{
		db: store,
	}
}
