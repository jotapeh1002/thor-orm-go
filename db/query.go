package db

import (
	"database/sql"
	"fmt"
	"strings"
)

/* -------------------------------------------------------------------------- */
/*                         query builder: where clause                       */
/* -------------------------------------------------------------------------- */

type whereClause struct {
	column string
	op     string
	value  interface{}
}

type queryBuilder struct {
	table  *table
	wheres []whereClause
}

/** entry point pra Get/Update/Delete com filtro */
func (b *tableBuilder) Query() *queryBuilder {
	return &queryBuilder{table: b.table}
}

func (q *queryBuilder) Where(column string, op string, value interface{}) *queryBuilder {
	q.wheres = append(q.wheres, whereClause{
		column: column,
		op:     op,
		value:  value,
	})
	return q
}

/** monta "WHERE a = $1 AND b = $2", começando o placeholder em startIndex */
func (q *queryBuilder) buildWhere(startIndex int) (string, []interface{}) {
	if len(q.wheres) == 0 {
		return "", nil
	}

	parts := make([]string, 0, len(q.wheres))
	args := make([]interface{}, 0, len(q.wheres))
	idx := startIndex

	for _, w := range q.wheres {
		parts = append(parts, fmt.Sprintf("%s %s $%d", w.column, w.op, idx))
		args = append(args, w.value)
		idx++
	}

	return " WHERE " + strings.Join(parts, " AND "), args
}

/* -------------------------------------------------------------------------- */
/*                                    INSERT                                  */
/* -------------------------------------------------------------------------- */

func (b *tableBuilder) Insert(values map[string]interface{}) error {
	t := b.table

	if len(values) == 0 {
		return fmt.Errorf("db: insert on table %q has no values", t.tableName)
	}

	columns := make([]string, 0, len(values))
	placeholders := make([]string, 0, len(values))
	args := make([]interface{}, 0, len(values))

	i := 1
	for col, val := range values {
		columns = append(columns, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, val)
		i++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s);",
		t.tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	if _, err := t.DB.Exec(query, args...); err != nil {
		return fmt.Errorf("db: failed to insert into %q: %w", t.tableName, err)
	}
	return nil
}

/** igual Insert, mas retorna uma coluna via RETURNING (ex: o id gerado) */
func (b *tableBuilder) InsertReturning(values map[string]interface{}, returningColumn string) (interface{}, error) {
	t := b.table

	if len(values) == 0 {
		return nil, fmt.Errorf("db: insert on table %q has no values", t.tableName)
	}

	columns := make([]string, 0, len(values))
	placeholders := make([]string, 0, len(values))
	args := make([]interface{}, 0, len(values))

	i := 1
	for col, val := range values {
		columns = append(columns, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, val)
		i++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING %s;",
		t.tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
		returningColumn,
	)

	var result interface{}
	if err := t.DB.QueryRow(query, args...).Scan(&result); err != nil {
		return nil, fmt.Errorf("db: failed to insert into %q: %w", t.tableName, err)
	}
	return result, nil
}

/* -------------------------------------------------------------------------- */
/*                                     GET                                    */
/* -------------------------------------------------------------------------- */

/** columns vazio = SELECT * */
func (q *queryBuilder) Get(columns ...string) (*sql.Rows, error) {
	cols := "*"
	if len(columns) > 0 {
		cols = strings.Join(columns, ", ")
	}

	whereSQL, args := q.buildWhere(1)

	query := fmt.Sprintf("SELECT %s FROM %s%s;", cols, q.table.tableName, whereSQL)

	rows, err := q.table.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("db: failed to select from %q: %w", q.table.tableName, err)
	}
	return rows, nil
}

/* -------------------------------------------------------------------------- */
/*                                   UPDATE                                   */
/* -------------------------------------------------------------------------- */

func (q *queryBuilder) Update(values map[string]interface{}) error {
	if len(values) == 0 {
		return fmt.Errorf("db: update on table %q has no values", q.table.tableName)
	}

/** trava de segurança: sem Where(), não deixa fazer UPDATE em tudo por acidente */
	if len(q.wheres) == 0 {
		return fmt.Errorf("db: update on table %q requires at least one Where()", q.table.tableName)
	}

	sets := make([]string, 0, len(values))
	args := make([]interface{}, 0, len(values)+len(q.wheres))

	i := 1
	for col, val := range values {
		sets = append(sets, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}

	whereSQL, whereArgs := q.buildWhere(i)
	args = append(args, whereArgs...)

	query := fmt.Sprintf("UPDATE %s SET %s%s;", q.table.tableName, strings.Join(sets, ", "), whereSQL)

	if _, err := q.table.DB.Exec(query, args...); err != nil {
		return fmt.Errorf("db: failed to update %q: %w", q.table.tableName, err)
	}
	return nil
}

/* -------------------------------------------------------------------------- */
/*                                   DELETE                                   */
/* -------------------------------------------------------------------------- */

func (q *queryBuilder) Delete() error {

/** trava de segurança: sem Where(), não deixa fazer DELETE em tudo por acidente */
	if len(q.wheres) == 0 {
		return fmt.Errorf("db: delete on table %q requires at least one Where()", q.table.tableName)
	}

	whereSQL, args := q.buildWhere(1)
	query := fmt.Sprintf("DELETE FROM %s%s;", q.table.tableName, whereSQL)

	if _, err := q.table.DB.Exec(query, args...); err != nil {
		return fmt.Errorf("db: failed to delete from %q: %w", q.table.tableName, err)
	}
	return nil
}