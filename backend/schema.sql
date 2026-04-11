CREATE TABLE warehouses (
    id SERIAL PRIMARY KEY,
    code VARCHAR(100) UNIQUE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    addr TEXT,
    contact VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW() 
)

CREATE TABLE locations (
    id SERIAL PRIMARY KEY,
    warehouse_id INTEGER NOT NULL REFERENCES warehouses(id) ON DELETE RESTRICT,
    warecode VARCHAR(50) UNIQUE NOT NULL,
    floor INT,
    quater VARCHAR(10),
    aisle VARCHAR(10),
    shelf VARCHAR(10),
    rack VARCHAR(10) NOT NULL DEFAULT 'S1',
    temperature_type VARCHAR(50),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_loc_warecode ON locations(warehouse_id, quater);
CREATE INDEX idx_loc_warerack ON locations(warehouse_id, quater, aisle, shelf, rack);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    skucode VARCHAR(50) NOT NULL,
    category VARCHAR(50),
    shelf_life INT,
    minthreshold INT,
    is_hazardous BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    pid INTEGER NOT NULL REFERENCES products(id),
    locid INTEGER NOT NULL REFERENCES locations(id),
    batchn VARCHAR(50) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    expiry DATE NOT NULL,
    mfg_date DATE NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
    UNIQUE(pid, locid, batchn, expiry)
);


CREATE INDEX idx_inv_expiry ON inventory(expiry);
CREATE INDEX idx_inv_pid ON inventory(pid, locid);
CREATE INDEX idx_inv_batch ON inventory(pid, batchn);

CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    ttype VARCHAR(20) NOT NULL CHECK (type IN ('INBOUND', 'OUTBOUND', 'TRANSFER')),
    pid INTEGER REFERENCES products(id),
    locid INTEGER REFERENCES locations(id),
    batchn VARCHAR(50),
    qchange INTEGER NOT NULL,
    reference_id VARCHAR(50),
    userid INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    userid SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    pwdhash VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    urole VARCHAR(20) DEFAULT 'WORKER' CHECK (role IN ('ADMIN', 'MANAGER', 'WORKER')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

