CREATE TABLE quotes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    destino TEXT NOT NULL,
    data_inicio TEXT NOT NULL,
    data_fim TEXT NOT NULL,
    dias_cobrados INTEGER NOT NULL,
    desconto_grupo_percentual REAL NOT NULL,
    total_final REAL NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE quote_travelers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    quote_id INTEGER NOT NULL,
    nome TEXT NOT NULL,
    data_nascimento TEXT NOT NULL,
    idade INTEGER NOT NULL,
    subtotal REAL NOT NULL,
    subtotal_bruto REAL NOT NULL,
    FOREIGN KEY (quote_id) REFERENCES quotes(id) ON DELETE CASCADE
);

CREATE TABLE quote_traveler_addons (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    quote_traveler_id INTEGER NOT NULL,
    adicional TEXT NOT NULL,
    FOREIGN KEY (quote_traveler_id) REFERENCES quote_travelers(id) ON DELETE CASCADE
);

CREATE TABLE quote_warnings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    quote_id INTEGER NOT NULL,
    mensagem TEXT NOT NULL,
    FOREIGN KEY (quote_id) REFERENCES quotes(id) ON DELETE CASCADE
);

CREATE INDEX idx_quote_travelers_quote_id ON quote_travelers(quote_id);
CREATE INDEX idx_quote_traveler_addons_traveler_id ON quote_traveler_addons(quote_traveler_id);
CREATE INDEX idx_quote_warnings_quote_id ON quote_warnings(quote_id);
