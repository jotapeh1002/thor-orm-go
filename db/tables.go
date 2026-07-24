package db

import "database/sql"

/* -------------------------------------------------------------------------- */
/*                    relation to tables and create table                     */
/* -------------------------------------------------------------------------- */

/** fields in the table */
type field struct {
	name          string
	typeSQL       string
	primaryKey    bool
	notNull       bool
	autoIncrement bool
	unique        bool
	defaultSQL    *string
	relation      *relation
}

type table struct {
	tableName string
	DB        *sql.DB
	fields    []field
	overwrite    bool
}

type tableBuilder struct {
	table *table
}

type fieldBuilder struct {
	table *table
	field *field
}

type relation struct {
	table  *table
	column string
}

func (thor *ThorConn) Table(name string) *tableBuilder {
	return &tableBuilder{
		table: &table{
			tableName: name,
			DB:        thor.DB,
		},
	}
}

func (t *table) addField(name string) *fieldBuilder {
	t.fields = append(t.fields, field{
		name: name,
	})

	return &fieldBuilder{
		table: t,
		field: &t.fields[len(t.fields)-1],
	}
}

func (b *tableBuilder) Field(name string) *fieldBuilder {
	return b.table.addField(name)
}

func (b *fieldBuilder) Field(name string) *fieldBuilder {
	return b.table.addField(name)
}