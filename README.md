# ⚡ thorm-go 
> Esta aplicaçao esta e desenvolvimento, e foi criada apenas para testar e estudar fundamentos da linguagem, não chega a ter todos os padroes de segurança de um orm padrão 

> THOR ORM em Go para PostgreSQL priorizando o padrão BUILDER "vindo de um userio de java e C# :)" e tambem usando `pgx`, com uma API fluente para criar tabelas, inserir, consultar, atualizar e remover dados sem escrever SQL manualmente.

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)]()
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-supported-336791?logo=postgresql)]()
[![License](https://img.shields.io/badge/license-MIT-green)]()

---

## ✨ Features

- ✅ Schema builder fluente
- ✅ Criação de tabelas
- ✅ UUID, INTEGER, VARCHAR, BOOLEAN, TEXT e outros tipos
- ✅ Primary key
- ✅ Auto increment
- ✅ Unique / Not Null / Default
- ✅ Foreign keys
- ✅ Insert
- ✅ Insert Returning
- ✅ Select com Where
- ✅ Update protegido contra update global
- ✅ Delete protegido contra delete global
- ✅ Validação automática de schema

> Feito principalmente para PostgreSQL.
>
> O SQL gerado usa placeholders `$1`, `$2`, etc. Portanto MySQL e SQLite precisam de adaptação.

---

# 📦 Instalação

```bash
go get github.com/jotapeh1002/thorm-go
```

Opcional para UUID:

```bash
go get github.com/google/uuid
```

Import:

```go
import "github.com/jotapeh1002/thorm-go/db"
```

---

# 🔌 Conexão

```go
conn, err := db.NewThorConn(
    "postgres://admin:admin123@localhost:5432/mydb?sslmode=disable",
    "pgx",
)

if err != nil {
    log.Fatal(err)
}

defer conn.DB.Close()
```

O `conn.DB` expõe o `*sql.DB` padrão do Go.

Você pode usar diretamente:

```go
conn.DB.Query(...)
conn.DB.Exec(...)
```

quando precisar de SQL personalizado.

---

# 🏗️ Criando tabelas

Toda tabela começa com:

```go
table := conn.Table("users")
```

Depois adicionamos campos:

```go
err := table.
    Field("id").
    UUID().
    PrimaryKey().
    
    Field("email").
    Varchar(180).
    NotNull().
    Unique().
    
    Apply()
```

O método `.Apply()`:

1. valida o schema
2. gera o SQL
3. executa o CREATE TABLE

---

# 🧱 Tipos disponíveis

| Método | SQL |
|---|---|
| `.Int()` | INTEGER |
| `.UUID()` | UUID |
| `.Varchar(size)` | VARCHAR |
| `.Bool()` | BOOLEAN |
| `.Float()` | FLOAT |
| `.Text()` | TEXT |
| `.Date()` | DATE |
| `.Timestamp()` | TIMESTAMP |

Exemplo:

```go
Field("age").Int()

Field("name").Varchar(120)

Field("created_at").Timestamp()
```

---

# ⚙️ Modificadores

| Método | Resultado |
|-|-|
| `.PrimaryKey()` | PRIMARY KEY + NOT NULL |
| `.NotNull()` | NOT NULL |
| `.Unique()` | UNIQUE |
| `.AutoIncrement()` | GENERATED ALWAYS AS IDENTITY |
| `.Default(value)` | DEFAULT value |
| `.ForeignKey()` | REFERENCES |

Exemplo:

```go
Field("id").
    Int().
    PrimaryKey().
    AutoIncrement()
```

Gera:

```sql
id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY
```

---

# 🔗 Foreign Key

Exemplo:

```go
organizations :=
    conn.Table("organizations")

organizations.
    Field("id").
    UUID().
    PrimaryKey().
    Apply()


users :=
    conn.Table("users")


users.
    Field("id").
    UUID().
    PrimaryKey().
    
    Field("organization_id").
    UUID().
    ForeignKey(organizations, "id").
    
    Apply()
```

SQL gerado:

```sql
organization_id UUID REFERENCES organizations(id)
```

⚠️ A tabela referenciada deve existir antes.

---

# 🔥 Overwrite

Para recriar uma tabela:

```go
users.
    Overwrite().
    Field("id").
    UUID().
    PrimaryKey().
    Apply()
```

Executa:

```sql
DROP TABLE IF EXISTS users CASCADE;
CREATE TABLE users (...);
```

⚠️ Use somente em desenvolvimento.

---

# ➕ Insert

## Insert simples

```go
err := conn.Table("users").
Insert(map[string]interface{}{
    "email": "user@email.com",
})
```

---

## Insert Returning

Retorna uma coluna criada:

```go
id, err := conn.Table("users").
InsertReturning(
    map[string]interface{}{
        "email": "user@email.com",
    },
    "id",
)
```

Retorno:

```go
interface{}
```

Faça conversão:

```go
userID := id.(string)
```

---

# 🔎 Select

```go
rows, err :=
conn.Table("users").
Query().
Where("active", "=", true).
Get("id", "email")


defer rows.Close()


for rows.Next(){

    var id string
    var email string

    rows.Scan(
        &id,
        &email,
    )
}
```

---

# ✏️ Update

```go
err :=
conn.Table("users").
Query().
Where("id", "=", userID).
Update(map[string]interface{}{
    "active": true,
})
```

Por segurança:

```go
Update()
```

sem:

```go
Where()
```

retorna erro.

---

# 🗑️ Delete

```go
err :=
conn.Table("users").
Query().
Where("id", "=", userID).
Delete()
```

Também exige:

```go
Where()
```

para evitar apagar a tabela inteira sem querer.

---

# 🧪 Validações

Antes de criar uma tabela o ORM verifica:

- tabela sem campos
- campo sem tipo
- campo duplicado
- ausência de primary key
- múltiplas primary keys

Exemplo:

```text
db: table "users" has no primary key defined
```

---

# ⚠️ Limitações atuais

## PostgreSQL only

O SQL usa:

```sql
$1
$2
$3
```

Então outros bancos precisam de adaptação.

---

## Sem migrations

Atualmente:

```
schema esperado
        |
        |
        v
CREATE TABLE
```

Não existe:

- ALTER TABLE automático
- comparação de schema
- versionamento de migrations

---

## UUID

O ORM não gera UUID automaticamente.

Use:

```go
uuid.NewString()
```

ou:

```go
Default("gen_random_uuid()")
```

---

## Segurança de nomes

Nomes de tabela e coluna são definidos no código:

```go
Table("users")
```

Evite usar entrada do usuário como nome de tabela/coluna.

# 📄 License

MIT License
