// removed_text_embeddings.go
// Clears a dataset's embeddings when a change of its columns removes a text they may contain.
// Bridges column deletion and type changes with the stored vectors and the refresh queue.
// Exists because a stored embedding does not tell which texts it was made of.
package ai_features

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"easelect/backend/core_components/dbutils"

	"github.com/lib/pq"
)

// TextColumns is which text columns a dataset, and the datasets that inherit from it,
// had before a change. Columns are known by number, so a rename is not a removal.
type TextColumns struct {
	columns map[textColumn]bool
}

type textColumn struct {
	relation int64
	number   int64
}

// ReadTextColumns records the text columns before a change of the dataset's columns.
// The table name is used as the change itself uses it, unquoted.
func ReadTextColumns(tx dbutils.Querier, tableName string) (TextColumns, error) {
	text := TextColumns{columns: map[textColumn]bool{}}
	rows, err := tx.Query(`
		WITH RECURSIVE affected(oid) AS (
			SELECT pg_catalog.to_regclass($1)::oid
			UNION
			SELECT child.inhrelid FROM pg_catalog.pg_inherits child JOIN affected ON child.inhparent = affected.oid
		)
		SELECT attribute.attrelid::bigint, attribute.attnum::bigint
		FROM affected
		JOIN pg_catalog.pg_attribute attribute ON attribute.attrelid = affected.oid
		JOIN pg_catalog.pg_type kind ON kind.oid = attribute.atttypid
		WHERE attribute.attnum > 0 AND NOT attribute.attisdropped AND kind.typcategory = 'S'`, tableName)
	if err != nil {
		return text, fmt.Errorf("read text columns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var column textColumn
		if err := rows.Scan(&column.relation, &column.number); err != nil {
			return text, fmt.Errorf("scan text column: %w", err)
		}
		text.columns[column] = true
	}
	return text, rows.Err()
}

// ClearRemoved clears the embeddings of every dataset that has lost one of the recorded
// text columns, in the change's own transaction and after the change: the change holds
// the dataset's exclusive lock by then, so no result computed from the removed text can
// be stored between the clearing and the commit. Where generation is on and fields are
// still approved, every row's embedding is queued again; elsewhere the dataset is left
// without embeddings until someone generates them.
func (text TextColumns) ClearRemoved(tx dbutils.Querier) error {
	relations := map[int64]bool{}
	for column := range text.columns {
		relations[column.relation] = true
	}
	for relation := range relations {
		removed, err := text.lostIn(tx, relation)
		if err != nil {
			return err
		}
		if removed {
			if err := clearRelationEmbeddings(tx, relation); err != nil {
				return err
			}
		}
	}
	return nil
}

func (text TextColumns) lostIn(tx dbutils.Querier, relation int64) (bool, error) {
	numbers := pq.Int64Array{}
	for column := range text.columns {
		if column.relation == relation {
			numbers = append(numbers, column.number)
		}
	}
	var remaining int
	err := tx.QueryRow(`
		SELECT count(*)
		FROM pg_catalog.pg_attribute attribute
		JOIN pg_catalog.pg_type kind ON kind.oid = attribute.atttypid
		WHERE attribute.attrelid = $1::bigint::oid AND attribute.attnum = ANY($2::bigint[])
		  AND NOT attribute.attisdropped AND kind.typcategory = 'S'`, relation, numbers).Scan(&remaining)
	if err != nil {
		return false, fmt.Errorf("read remaining text columns: %w", err)
	}
	return remaining < len(numbers), nil
}

// clearRelationEmbeddings clears one relation's own rows. Descendants are relations of
// their own here: each is cleared when it lost a text itself.
func clearRelationEmbeddings(tx dbutils.Querier, relation int64) error {
	var schema, name string
	var general, holdsRows bool
	if err := tx.QueryRow(`
		SELECT namespace.nspname, relation.relname, EXISTS (
			SELECT 1 FROM pg_catalog.pg_attribute vector
			JOIN pg_catalog.pg_type kind ON kind.oid = vector.atttypid
			LEFT JOIN pg_catalog.pg_type base ON kind.typtype = 'd' AND base.oid = kind.typbasetype
			WHERE vector.attrelid = relation.oid AND vector.attname = 'embedding_vector'
			  AND vector.attnum > 0 AND NOT vector.attisdropped AND COALESCE(base.typname, kind.typname) = 'vector'),
			relation.relkind <> 'p'
		FROM pg_catalog.pg_class relation
		JOIN pg_catalog.pg_namespace namespace ON namespace.oid = relation.relnamespace
		WHERE relation.oid = $1::bigint::oid`, relation).Scan(&schema, &name, &general, &holdsRows); err != nil {
		return fmt.Errorf("read the changed dataset: %w", err)
	}
	if general && holdsRows {
		if err := clearGeneralEmbeddings(tx, relation, pq.QuoteIdentifier(schema)+"."+pq.QuoteIdentifier(name)); err != nil {
			return err
		}
	}
	language, err := clearLanguageEmbeddings(tx, relation, schema, name)
	if err != nil || schema != "public" || (!general && !language) {
		return err
	}
	return requeueClearedEmbeddings(tx, name)
}

// clearGeneralEmbeddings empties the column. A dataset whose own constraints refuse an
// empty one gets zero vectors instead, which match nothing.
func clearGeneralEmbeddings(tx dbutils.Querier, relation int64, qualified string) error {
	return clearStored(tx, relation, qualified, triggerOnUpdate,
		"SELECT 1 FROM ONLY "+qualified+" WHERE vector_norm(embedding_vector) > 0",
		"UPDATE ONLY "+qualified+" SET embedding_vector = NULL WHERE embedding_vector IS NOT NULL",
		"UPDATE ONLY "+qualified+" SET embedding_vector = embedding_vector - embedding_vector WHERE embedding_vector IS NOT NULL")
}

// clearLanguageEmbeddings empties the dataset's language table. The name is found as the
// writers form it, PostgreSQL's 63-byte limit included, and the table is emptied only if
// it is another relation with a language table's columns: the limit can turn the name of
// a long-named dataset's language table into the dataset's own, or another dataset's.
// A key from its rows to another dataset's rows refuses the change: emptying it would lose
// that dataset's embeddings, and leaving it might keep the removed text's. Nothing else is
// required of it: installations have language tables without any key and ones registered
// as datasets.
func clearLanguageEmbeddings(tx dbutils.Querier, relation int64, schema, name string) (bool, error) {
	var helper int64
	var qualified string
	var ofAnother bool
	err := tx.QueryRow(`
		SELECT helper.oid::bigint, pg_catalog.format('%I.%I', namespace.nspname, helper.relname), EXISTS (
			SELECT 1 FROM pg_catalog.pg_constraint key
			JOIN pg_catalog.pg_attribute host ON host.attrelid = key.conrelid AND host.attnum = ANY (key.conkey)
			WHERE key.conrelid = helper.oid AND key.contype = 'f' AND key.conparentid = 0
			  AND host.attname = 'host_row_id' AND key.confrelid <> $2::bigint::oid)
		FROM pg_catalog.pg_class helper
		JOIN pg_catalog.pg_namespace namespace ON namespace.oid = helper.relnamespace
		WHERE helper.oid = pg_catalog.to_regclass($1) AND helper.oid <> $2::bigint::oid AND helper.relkind IN ('r', 'p')
		  AND (SELECT count(*) FROM pg_catalog.pg_attribute part
		       JOIN pg_catalog.pg_type kind ON kind.oid = part.atttypid
		       WHERE part.attrelid = helper.oid AND part.attnum > 0 AND NOT part.attisdropped
		         AND (part.attname IN ('host_row_id', 'language_code')
		              OR (part.attname = 'embedding' AND kind.typname = 'vector'))) = 3`,
		pq.QuoteIdentifier(schema)+"."+pq.QuoteIdentifier(name+"_lang_embeddings"), relation).Scan(&helper, &qualified, &ofAnother)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find language embeddings: %w", err)
	}
	if ofAnother {
		return false, errors.New("the dataset's language table refers to another dataset's rows")
	}
	return true, clearStored(tx, helper, qualified, triggerOnDelete, "SELECT 1 FROM "+qualified, "DELETE FROM "+qualified)
}

// The events a trigger is made for, as PostgreSQL stores them.
const (
	triggerOnDelete = 8
	triggerOnUpdate = 16
)

// clearStored runs the first statement the table's constraints accept, without the table's
// own triggers of that event, for nobody edited these rows, and past row security, which
// would leave rows out. Both settings are lifted from this one table only where they are on
// and put back as they were, in the same transaction, so nobody else sees them lifted. The
// result is checked before the change may go on.
func clearStored(tx dbutils.Querier, relation int64, qualified string, event int, remaining string, statements ...string) error {
	lift, restore, err := readOwnRules(tx, relation, event)
	if err != nil {
		return err
	}
	if len(lift) > 0 {
		if _, err := tx.Exec("ALTER TABLE ONLY " + qualified + " " + strings.Join(lift, ", ")); err != nil {
			return fmt.Errorf("lift the table's own rules: %w", err)
		}
	}
	if err := runFirstAccepted(tx, statements); err != nil {
		return fmt.Errorf("clear embeddings: %w", err)
	}
	var kept bool
	if err := tx.QueryRow("SELECT pg_catalog.row_security_active($1::bigint::oid) OR EXISTS ("+remaining+")", relation).Scan(&kept); err != nil {
		return fmt.Errorf("check cleared embeddings: %w", err)
	}
	if kept {
		return errors.New("the dataset's embeddings could not be cleared")
	}
	if len(restore) > 0 {
		if _, err := tx.Exec("ALTER TABLE ONLY " + qualified + " " + strings.Join(restore, ", ")); err != nil {
			return fmt.Errorf("restore the table's own rules: %w", err)
		}
	}
	return nil
}

func readOwnRules(tx dbutils.Querier, relation int64, event int) (lift, restore []string, err error) {
	rows, err := tx.Query(`
		SELECT pg_catalog.quote_ident(trigger.tgname), trigger.tgenabled = 'A'
		FROM pg_catalog.pg_trigger trigger
		WHERE trigger.tgrelid = $1::bigint::oid AND NOT trigger.tgisinternal
		  AND trigger.tgenabled IN ('O', 'A') AND trigger.tgtype & $2::int <> 0
		ORDER BY trigger.tgname`, relation, event)
	if err != nil {
		return nil, nil, fmt.Errorf("read triggers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var trigger string
		var always bool
		if err := rows.Scan(&trigger, &always); err != nil {
			return nil, nil, fmt.Errorf("scan trigger: %w", err)
		}
		enable := "ENABLE TRIGGER "
		if always {
			enable = "ENABLE ALWAYS TRIGGER "
		}
		lift, restore = append(lift, "DISABLE TRIGGER "+trigger), append(restore, enable+trigger)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("read triggers: %w", err)
	}
	_ = rows.Close()
	var forced bool
	if err := tx.QueryRow(`SELECT relforcerowsecurity FROM pg_catalog.pg_class WHERE oid = $1::bigint::oid`, relation).Scan(&forced); err != nil {
		return nil, nil, fmt.Errorf("read row security: %w", err)
	}
	if forced {
		lift, restore = append(lift, "NO FORCE ROW LEVEL SECURITY"), append(restore, "FORCE ROW LEVEL SECURITY")
	}
	return lift, restore, nil
}

// runFirstAccepted tries the next statement only when the table's own constraints or
// generated columns refused the previous one.
func runFirstAccepted(tx dbutils.Querier, statements []string) error {
	var refused error
	for _, statement := range statements {
		if _, err := tx.Exec("SAVEPOINT clear_embeddings"); err != nil {
			return err
		}
		_, refused = tx.Exec(statement)
		if refused == nil {
			_, err := tx.Exec("RELEASE SAVEPOINT clear_embeddings")
			return err
		}
		var reason *pq.Error
		if !errors.As(refused, &reason) || (reason.Code.Class() != "22" && reason.Code.Class() != "23") {
			return refused
		}
		if _, err := tx.Exec("ROLLBACK TO SAVEPOINT clear_embeddings"); err != nil {
			return err
		}
	}
	return refused
}

// requeueClearedEmbeddings asks for new embeddings. It is a convenience: whatever keeps a
// dataset from being queued must not keep its column from being removed.
func requeueClearedEmbeddings(tx dbutils.Querier, tableName string) error {
	if _, err := tx.Exec("SAVEPOINT requeue_cleared_embeddings"); err != nil {
		return fmt.Errorf("requeue savepoint: %w", err)
	}
	if err := enqueueApprovedDataset(tx, tableName); err != nil {
		log.Printf("[embedding-refresh] cleared dataset was not queued dataset=%q code=requeue_error", tableName)
		if _, err := tx.Exec("ROLLBACK TO SAVEPOINT requeue_cleared_embeddings"); err != nil {
			return fmt.Errorf("requeue rollback: %w", err)
		}
	}
	if _, err := tx.Exec("RELEASE SAVEPOINT requeue_cleared_embeddings"); err != nil {
		return fmt.Errorf("requeue release: %w", err)
	}
	return nil
}

func enqueueApprovedDataset(tx dbutils.Querier, tableName string) error {
	tableUID, sources, err := ResolveExternalEmbeddingSourceColumns(tx, tableName)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && len(sources) == 0) {
		return nil // Not registered, generation off, or no approved field left.
	}
	if err != nil {
		return err
	}
	_, err = EnqueueAllEmbeddingRefreshJobs(tx, tableName, tableUID)
	return err
}
