package db

import "fmt"

/* -------------------------------------------------------------------------- */
/*                     Field builder: types and modifiers                     */
/* -------------------------------------------------------------------------- */

func (b *fieldBuilder) Int() *fieldBuilder {
	b.field.typeSQL = "INTEGER"
	return b
}

func (b *fieldBuilder) Varchar(size int) *fieldBuilder {
	if size <= 0 || size > 255 {
		size = 255
	}

	b.field.typeSQL = fmt.Sprintf("VARCHAR(%d)", size)
	return b
}

func (b *fieldBuilder) Bool() *fieldBuilder {
	b.field.typeSQL = "BOOLEAN"
	return b
}

func (b *fieldBuilder) Float() *fieldBuilder {
	b.field.typeSQL = "FLOAT"
	return b
}

func (b *fieldBuilder) Text() *fieldBuilder {
	b.field.typeSQL = "TEXT"
	return b
}

func (b *fieldBuilder) Date() *fieldBuilder {
	b.field.typeSQL = "DATE"
	return b
}

func (b *fieldBuilder) Timestamp() *fieldBuilder {
	b.field.typeSQL = "TIMESTAMP"
	return b
}

func (b *fieldBuilder) UUID() *fieldBuilder {
	b.field.typeSQL = "UUID"
	return b
}

/** only marks the flag and type default, doesn't force overwrite an existing type */
func (b *fieldBuilder) PrimaryKey() *fieldBuilder {
	b.field.primaryKey = true
	b.field.notNull = true

	if b.field.typeSQL == "" {
		b.field.typeSQL = "INTEGER"
	}
	return b
}

func (b *fieldBuilder) NotNull() *fieldBuilder {
	b.field.notNull = true
	return b
}

func (b *fieldBuilder) AutoIncrement() *fieldBuilder {
	b.field.autoIncrement = true
	return b
}

func (b *fieldBuilder) Unique() *fieldBuilder {
	b.field.unique = true
	return b
}

func (b *fieldBuilder) Default(value string) *fieldBuilder {
	b.field.defaultSQL = &value
	return b
}

func (b *fieldBuilder) ForeignKey(ref *tableBuilder, column string) *fieldBuilder {
	b.field.relation = &relation{
		table:  ref.table,
		column: column,
	}
	return b
}