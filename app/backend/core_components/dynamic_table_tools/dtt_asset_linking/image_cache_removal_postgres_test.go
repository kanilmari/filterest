// image_cache_removal_postgres_test.go
// Proves that removing a dataset's cached picture column clears the embeddings made of it.
// Connects the image capability's removal step with stored embeddings in disposable PostgreSQL.
// Exists because the picture's address is a text an embedding may contain.
package dtt_asset_linking

import "testing"

func TestRemovingTheImageCacheClearsEmbeddingsPostgres(t *testing.T) {
	db := previewTestDB(t)
	seedPreviewFixture(t, db)
	if _, err := db.Exec(`CREATE EXTENSION vector;
		DROP TRIGGER about_card_picture_writes ON about;
		ALTER TABLE about ADD embedding_vector vector(2);
		CREATE TABLE about_lang_embeddings(host_row_id bigint, language_code text, embedding vector);
		INSERT INTO about(id,cached_image,embedding_vector) VALUES (1,'a.png','[1,0]');
		INSERT INTO about_lang_embeddings VALUES (1,'en','[1,0]')`); err != nil {
		t.Fatal(err)
	}
	for _, run := range []string{"first", "already removed"} {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if err := dropImageCache(tx, "about"); err != nil {
			t.Fatal(run, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		var general, language int
		if err := db.QueryRow(`SELECT (SELECT count(*) FROM about WHERE embedding_vector IS NOT NULL), (SELECT count(*) FROM about_lang_embeddings)`).
			Scan(&general, &language); err != nil || general != 0 || language != 0 {
			t.Fatalf("%s: embeddings remain: general=%d language=%d %v", run, general, language, err)
		}
	}
}
