// removed_text_embeddings_export_test.go
// Opens the stores of generated embeddings to the external PostgreSQL tests.
// Connects ai_features_test, which imports the column editors, with this package's writers.
// Exists because the column editors import this package, so an internal test cannot call them.
package ai_features

import (
	"context"
	"database/sql"
)

var (
	StoreStreamedEmbedding     = storeEmbeddingInDB
	ErrEmbeddingSourcesChanged = errEmbeddingSourcesChanged
)

// RunOneEmbeddingJob claims one queued job and processes it with the given generator.
func RunOneEmbeddingJob(db *sql.DB, generate func(context.Context, string) ([]float32, error)) error {
	job, err := claimEmbeddingRefreshJob(db)
	if err != nil {
		return err
	}
	return processEmbeddingRefreshJob(db, job, generate)
}
