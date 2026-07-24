package db

import "fmt"

/* -------------------------------------------------------------------------- */
/*                     validate fields and build create table                */
/* -------------------------------------------------------------------------- */

/** Overwrite ativa o modo destrutivo: se a tabela já existir, ela é
 *  dropada (DROP TABLE ... CASCADE) antes de ser recriada com Apply().
 *  Use com cuidado — isso apaga todos os dados da tabela.
 */
func (b *tableBuilder) Overwrite() *tableBuilder {
	b.table.overwrite = true
	return b
}

func (b *fieldBuilder) Apply() error {

	t := b.table

	if len(t.fields) == 0 {
		return fmt.Errorf("db: table %q has no fields", t.tableName)
	}

	seen := make(map[string]bool, len(t.fields))
	pkCount := 0

	for _, f := range t.fields {

		if f.typeSQL == "" {
			return fmt.Errorf(
				"db: field %q in table %q has no type defined (did you forget to call .Int()/.Varchar()/etc?)",
				f.name,
				t.tableName,
			)
		}

		if seen[f.name] {
			return fmt.Errorf(
				"db: field %q duplicated in table %q",
				f.name,
				t.tableName,
			)
		}

		seen[f.name] = true

		if f.primaryKey {
			pkCount++
		}
	}

	if pkCount == 0 {
		return fmt.Errorf(
			"db: table %q has no primary key defined",
			t.tableName,
		)
	}

	if pkCount > 1 {
		return fmt.Errorf(
			"db: table %q has more than one primary key",
			t.tableName,
		)
	}

/** se overwrite estiver ativo, apaga a tabela antes de recriar */
	if t.overwrite {
		dropQuery := "DROP TABLE IF EXISTS " + t.tableName + " CASCADE;"
		if _, err := t.DB.Exec(dropQuery); err != nil {
			return fmt.Errorf("db: failed to drop table %q before overwrite: %w", t.tableName, err)
		}
	}

	var query string

	query += "CREATE TABLE " + t.tableName + " (\n"

	for i, f := range t.fields {

		sql := "    " + f.name + " " + f.typeSQL

		if f.autoIncrement {
			sql += " GENERATED ALWAYS AS IDENTITY"
		}

		if f.primaryKey {
			sql += " PRIMARY KEY"
		}

		if f.notNull && !f.primaryKey {
			sql += " NOT NULL"
		}

		if f.unique {
			sql += " UNIQUE"
		}

		if f.defaultSQL != nil {
			sql += " DEFAULT " + *f.defaultSQL
		}

		if f.relation != nil {
			sql += fmt.Sprintf(" REFERENCES %s(%s)", f.relation.table.tableName, f.relation.column)
		}

		query += sql

		if i < len(t.fields)-1 {
			query += ",\n"
		}
	}

	query += "\n);"

	_, err := t.DB.Exec(query)

	if err != nil {
		return fmt.Errorf("failed to create table %q: %w", t.tableName, err)
	}
	return nil
}