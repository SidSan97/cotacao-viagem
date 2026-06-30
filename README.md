# Cotação de Viagem

API REST em Go para cálculo de cotações de seguro viagem. O serviço recebe dados da viagem e dos viajantes, aplica regras de tarifação por destino, idade, adicionais e desconto de grupo, retorna o valor detalhado da cotação e **persiste cada cotação calculada em SQLite**.

## Tecnologias

- **Go** 1.26+
- **Gin** — framework HTTP para roteamento e serialização JSON
- **SQLite** — persistência local das cotações (`modernc.org/sqlite`, driver puro Go)
- **golang-migrate** — versionamento e execução das migrations do banco

## Estrutura do projeto

```
cotacao-viagem/
├── main.go                 # Ponto de entrada: banco, migrations e servidor HTTP
├── database/
│   └── database.go         # Conexão SQLite e execução das migrations
├── handlers/
│   ├── quote_handler.go    # Handler HTTP da rota de cotação
│   └── deps.go             # Injeção do repositório
├── repositories/
│   └── quoteRepository.go  # Persistência das cotações no banco
├── services/
│   ├── quote_service.go    # Regras de negócio e cálculo da cotação
│   └── validation.go       # Validação de destino, datas e adicionais
├── models/
│   └── cotacao.go          # Estruturas de request (entrada da API)
├── migrations/
│   ├── 000001_create_quotes_table.up.sql
│   └── 000001_create_quotes_table.down.sql
├── data/
│   └── cotacao.db          # Banco SQLite (gerado em runtime, ignorado pelo Git)
├── go.mod
└── go.sum
```

### Responsabilidades

| Camada         | Arquivo                | Função                                                       |
|----------------|------------------------|--------------------------------------------------------------|
| `main`         | `main.go`              | Abre o banco, roda migrations, injeta dependências e sobe o servidor na porta `8080` |
| `database`     | `database.go`          | Conexão com SQLite e aplicação das migrations na inicialização |
| `handlers`     | `quote_handler.go`     | Valida o JSON, calcula a cotação e persiste o resultado      |
| `repositories` | `quoteRepository.go`   | Insere cotação, viajantes, adicionais e avisos em transação  |
| `services`     | `quote_service.go`     | Calcula dias, tarifas, adicionais e descontos                |
| `models`       | `cotacao.go`           | Define `CotacaoRequest` e `Viajante`                         |

## Regras de negócio

### Destinos e tarifa diária base

| Destino   | Tarifa diária (R$) |
|-----------|--------------------|
| `NACIONAL`| 10,00              |
| `AMERICAS`| 16,00              |
| `EUROPA`  | 22,00              |

Destinos fora dessa lista retornam **400 Bad Request**.

### Dias cobrados

- Calculado como: `(data_fim - data_inicio) + 1` dia.
- **Mínimo de 5 dias** cobrados, mesmo que o período informado seja menor.
- Datas devem estar no formato `YYYY-MM-DD`.

### Multiplicador por idade

A idade é calculada na **data de início da viagem**:

| Faixa etária | Multiplicador |
|--------------|---------------|
| até 17 anos  | 0,5×          |
| 18 a 64 anos | 1,0×          |
| 65 anos ou + | 2,0×          |

### Adicionais

| Código              | Efeito                                      | Restrição                          |
|---------------------|---------------------------------------------|------------------------------------|
| `BAGAGEM`           | + R$ 3,00 por dia cobrado                   | Sem restrição de idade             |
| `ESPORTES_AVENTURA` | + 25% sobre o subtotal do viajante          | Apenas entre 18 e 64 anos          |

Se `ESPORTES_AVENTURA` for solicitado fora da faixa etária, o adicional **não é aplicado** e um aviso é incluído na resposta.

### Desconto de grupo

- **10%** de desconto quando há **5 ou mais viajantes** na mesma cotação.
- O desconto é aplicado sobre o subtotal bruto de todos os viajantes.

### Fórmula por viajante

```
subtotal = tarifa_diária × dias_cobrados × multiplicador_idade
         + (25% do subtotal, se ESPORTES_AVENTURA aplicável)
         + (R$ 3,00 × dias_cobrados, se BAGAGEM)
```

```
total_final = subtotal_bruto - (subtotal_bruto × desconto_grupo% / 100)
```

Valores monetários são arredondados para 2 casas decimais.

## Persistência de dados

Toda cotação calculada com sucesso é salva automaticamente em `data/cotacao.db`. Na subida da aplicação, as migrations em `migrations/` são aplicadas antes de aceitar requisições.

### Schema (migration `000001`)

| Tabela                  | Conteúdo                                              |
|-------------------------|-------------------------------------------------------|
| `quotes`                | Dados gerais: destino, datas, dias cobrados, desconto e total |
| `quote_travelers`       | Viajantes da cotação: nome, nascimento, idade e subtotais |
| `quote_traveler_addons` | Adicionais efetivamente aplicados por viajante        |
| `quote_warnings`        | Avisos gerados no cálculo (ex.: adicional não aplicado) |

A inserção ocorre em **transação**: se qualquer registro falhar, nada é gravado.

### Migrations via CLI (opcional)

Com o [golang-migrate](https://github.com/golang-migrate/migrate) instalado:

```bash
migrate -path migrations -database "sqlite3://data/cotacao.db" up
migrate -path migrations -database "sqlite3://data/cotacao.db" down
```

> Na execução normal (`go run .` ou binário compilado), as migrations já rodam automaticamente — o CLI é útil para operação manual ou CI.

## API

### `POST /quotes`

Calcula a cotação de seguro viagem e persiste o resultado no banco SQLite.

#### Request

```json
{
  "destino": "EUROPA",
  "data_inicio": "2026-07-01",
  "data_fim": "2026-07-10",
  "viajantes": [
    {
      "nome": "Maria Silva",
      "data_nascimento": "1990-05-15",
      "adicionais": ["BAGAGEM", "ESPORTES_AVENTURA"]
    },
    {
      "nome": "João Silva",
      "data_nascimento": "2015-08-20",
      "adicionais": []
    }
  ]
}
```

| Campo                        | Tipo     | Descrição                                      |
|------------------------------|----------|------------------------------------------------|
| `destino`                    | string   | `NACIONAL`, `AMERICAS` ou `EUROPA`             |
| `data_inicio`                | string   | Data de início (`YYYY-MM-DD`)                  |
| `data_fim`                   | string   | Data de fim (`YYYY-MM-DD`)                     |
| `viajantes`                  | array    | Lista de viajantes                             |
| `viajantes[].nome`           | string   | Nome do viajante                               |
| `viajantes[].data_nascimento`| string   | Data de nascimento (`YYYY-MM-DD`)              |
| `viajantes[].adicionais`     | string[] | `BAGAGEM` e/ou `ESPORTES_AVENTURA`             |

#### Response `200 OK`

```json
{
  "dias_cobrados": 10,
  "viajantes": [
    {
      "viajante": {
        "nome": "Maria Silva",
        "idade": 36,
        "subtotal": 302.50,
        "adicionais_aplicados": ["BAGAGEM", "ESPORTES_AVENTURA"]
      },
      "subtotal_bruto": 302.50
    },
    {
      "viajante": {
        "nome": "João Silva",
        "idade": 10,
        "subtotal": 110.00,
        "adicionais_aplicados": []
      },
      "subtotal_bruto": 110.00
    }
  ],
  "avisos": [],
  "desconto_grupo_percentual": 0,
  "total_final": 412.50
}
```

| Campo                       | Descrição                                           |
|-----------------------------|-----------------------------------------------------|
| `dias_cobrados`             | Dias efetivamente cobrados (mínimo 5)               |
| `viajantes`                 | Detalhamento por viajante                           |
| `viajantes[].viajante`      | Dados calculados: idade, subtotal e adicionais      |
| `viajantes[].subtotal_bruto`| Subtotal antes do desconto de grupo                 |
| `avisos`                    | Mensagens sobre adicionais não aplicados            |
| `desconto_grupo_percentual` | Percentual de desconto (0 ou 10)                    |
| `total_final`               | Valor total da cotação após desconto de grupo       |

#### Response `400 Bad Request`

Retornado quando o JSON é inválido ou os dados não passam na validação:

| Situação | Exemplo de mensagem |
|----------|---------------------|
| Destino inválido | `destino inválido: deve ser AMERICAS, EUROPA, NACIONAL` |
| Data com formato incorreto | `data_inicio inválida: use o formato YYYY-MM-DD` |
| `data_fim` anterior a `data_inicio` | `data_fim deve ser igual ou posterior a data_inicio` |
| Data de nascimento inválida | `data_nascimento inválida para Maria: use o formato YYYY-MM-DD` |
| Nascimento após início da viagem | `data_nascimento inválida para Maria: não pode ser posterior à data de início da viagem` |
| Adicional desconhecido | `adicional inválido para Maria: SKI. Valores permitidos: BAGAGEM, ESPORTES_AVENTURA` |

```json
{
  "erro": "mensagem de erro"
}
```

#### Response `500 Internal Server Error`

Retornado quando o cálculo é válido, mas a persistência no banco falha:

```json
{
  "erro": "falha ao salvar cotação"
}
```

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior instalado

Verifique a instalação:

```bash
go version
```

## Instalação e execução

### 1. Clonar ou acessar o projeto

```bash
cd cotacao-viagem
```

### 2. Baixar dependências

```bash
go mod download
```

### 3. Executar em modo de desenvolvimento

```bash
go run .
```

O servidor sobe em **http://localhost:8080**. Na primeira execução, o diretório `data/` e o arquivo `data/cotacao.db` são criados automaticamente, e as migrations são aplicadas.

### 4. Compilar binário (opcional)

```bash
go build -o cotacao-viagem .
```

```bash
# Windows
.\cotacao-viagem.exe

# Linux / macOS
./cotacao-viagem
```

## Exemplos de uso

### cURL

```bash
curl -X POST http://localhost:8080/quotes \
  -H "Content-Type: application/json" \
  -d "{\"destino\":\"AMERICAS\",\"data_inicio\":\"2026-08-01\",\"data_fim\":\"2026-08-05\",\"viajantes\":[{\"nome\":\"Ana Costa\",\"data_nascimento\":\"1985-03-10\",\"adicionais\":[\"BAGAGEM\"]}]}"
```

### PowerShell

```powershell
$body = @{
  destino = "NACIONAL"
  data_inicio = "2026-06-01"
  data_fim = "2026-06-03"
  viajantes = @(
    @{
      nome = "Pedro Santos"
      data_nascimento = "1970-12-01"
      adicionais = @("ESPORTES_AVENTURA")
    }
  )
} | ConvertTo-Json -Depth 5

Invoke-RestMethod -Uri "http://localhost:8080/quotes" -Method POST -Body $body -ContentType "application/json"
```

> No exemplo acima, o período tem 3 dias, mas o mínimo cobrado é 5. O viajante tem 55 anos na data de início, então o multiplicador é 1,0× e `ESPORTES_AVENTURA` é aplicado (+25%).

### Exemplo com desconto de grupo

Envie 5 ou mais viajantes para obter `desconto_grupo_percentual: 10` e redução no `total_final`.

## Fluxo da requisição

```mermaid
sequenceDiagram
    participant Cliente
    participant Handler
    participant Service
    participant Repository
    participant SQLite

    Cliente->>Handler: POST /quotes (JSON)
    Handler->>Handler: Valida JSON (ShouldBindJSON)
    Handler->>Service: CalculateQuote(request)
    Service->>Service: Valida destino, datas e viajantes
    Service->>Service: Calcula dias cobrados
    Service->>Service: Para cada viajante: idade, tarifa, adicionais
    Service->>Service: Aplica desconto de grupo
    Service-->>Handler: CotacaoResponse
    Handler->>Repository: Save(request, response)
    Repository->>SQLite: INSERT em transação (quotes, viajantes, adicionais, avisos)
    SQLite-->>Repository: quote_id
    Repository-->>Handler: OK
    Handler-->>Cliente: 200 OK (JSON)
```

## Observações

- Cada cotação bem-sucedida é persistida em SQLite; o arquivo `data/cotacao.db` está no `.gitignore`.
- Não há autenticação; o endpoint é público.
- Logs de cotações salvas são impressos no console pelo handler (`fmt.Printf`).
- O modo padrão do Gin (`gin.Default()`) inclui middleware de log e recuperação de panics.
