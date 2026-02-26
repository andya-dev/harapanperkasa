-- ============================================================
--  SCHEMA TAMBAHAN: gudang, barang, stok, transaksi
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ----------------------------------------------------------
--  GUDANG (Warehouse)
-- ----------------------------------------------------------
CREATE TABLE gudang (
    id          UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    kode        VARCHAR(20)  NOT NULL UNIQUE,
    nama        VARCHAR(150) NOT NULL,
    alamat      TEXT,
    kota        VARCHAR(100),
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_by  UUID         REFERENCES users(id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ----------------------------------------------------------
--  KATEGORI BARANG
-- ----------------------------------------------------------
CREATE TABLE kategori_barang (
    id         SERIAL       PRIMARY KEY,
    nama       VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ----------------------------------------------------------
--  SATUAN BARANG  (pcs, kg, liter, box, dll)
-- ----------------------------------------------------------
CREATE TABLE satuan (
    id         SERIAL      PRIMARY KEY,
    nama       VARCHAR(50) NOT NULL UNIQUE
);

INSERT INTO satuan (nama) VALUES ('pcs'), ('kg'), ('gram'), ('liter'), ('ml'), ('box'), ('karton'), ('lusin');

-- ----------------------------------------------------------
--  BARANG (Item / Product master)
-- ----------------------------------------------------------
CREATE TABLE barang (
    id           UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    kode         VARCHAR(50)   NOT NULL UNIQUE,
    nama         VARCHAR(200)  NOT NULL,
    deskripsi    TEXT,
    kategori_id  INT           REFERENCES kategori_barang(id),
    satuan_id    INT           NOT NULL REFERENCES satuan(id),
    harga_beli   NUMERIC(15,2) NOT NULL DEFAULT 0,
    harga_jual   NUMERIC(15,2) NOT NULL DEFAULT 0,
    stok_minimum INT           NOT NULL DEFAULT 0,
    is_active    BOOLEAN       NOT NULL DEFAULT TRUE,
    created_by   UUID          REFERENCES users(id),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_barang_kode ON barang(kode);
CREATE INDEX idx_barang_nama ON barang(nama);

-- ----------------------------------------------------------
--  STOK per GUDANG
-- ----------------------------------------------------------
CREATE TABLE stok (
    id          UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    barang_id   UUID          NOT NULL REFERENCES barang(id),
    gudang_id   UUID          NOT NULL REFERENCES gudang(id),
    jumlah      INT           NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    UNIQUE (barang_id, gudang_id)
);

CREATE INDEX idx_stok_barang_gudang ON stok(barang_id, gudang_id);

-- ----------------------------------------------------------
--  SUPPLIER
-- ----------------------------------------------------------
CREATE TABLE supplier (
    id         UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    kode       VARCHAR(20)  NOT NULL UNIQUE,
    nama       VARCHAR(150) NOT NULL,
    telepon    VARCHAR(20),
    email      VARCHAR(150),
    alamat     TEXT,
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ----------------------------------------------------------
--  BARANG MASUK  (Purchase / Penerimaan)
-- ----------------------------------------------------------
CREATE TABLE barang_masuk (
    id           UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    nomor        VARCHAR(50)   NOT NULL UNIQUE,   -- auto-generated, e.g. BM-20240101-0001
    gudang_id    UUID          NOT NULL REFERENCES gudang(id),
    supplier_id  UUID          REFERENCES supplier(id),
    tanggal      DATE          NOT NULL DEFAULT CURRENT_DATE,
    catatan      TEXT,
    total_item   INT           NOT NULL DEFAULT 0,
    total_nilai  NUMERIC(15,2) NOT NULL DEFAULT 0,
    status       VARCHAR(20)   NOT NULL DEFAULT 'draft',  -- draft | confirmed | cancelled
    created_by   UUID          REFERENCES users(id),
    confirmed_by UUID          REFERENCES users(id),
    confirmed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_barang_masuk_gudang  ON barang_masuk(gudang_id);
CREATE INDEX idx_barang_masuk_tanggal ON barang_masuk(tanggal);
CREATE INDEX idx_barang_masuk_status  ON barang_masuk(status);

CREATE TABLE barang_masuk_detail (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    barang_masuk_id UUID          NOT NULL REFERENCES barang_masuk(id) ON DELETE CASCADE,
    barang_id       UUID          NOT NULL REFERENCES barang(id),
    jumlah          INT           NOT NULL CHECK (jumlah > 0),
    harga_satuan    NUMERIC(15,2) NOT NULL DEFAULT 0,
    subtotal        NUMERIC(15,2) GENERATED ALWAYS AS (jumlah * harga_satuan) STORED
);

-- ----------------------------------------------------------
--  BARANG KELUAR  (Sales / Pengiriman / Pengeluaran)
-- ----------------------------------------------------------
CREATE TABLE barang_keluar (
    id           UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    nomor        VARCHAR(50)   NOT NULL UNIQUE,   -- e.g. BK-20240101-0001
    gudang_id    UUID          NOT NULL REFERENCES gudang(id),
    tujuan       VARCHAR(200),
    tanggal      DATE          NOT NULL DEFAULT CURRENT_DATE,
    catatan      TEXT,
    total_item   INT           NOT NULL DEFAULT 0,
    total_nilai  NUMERIC(15,2) NOT NULL DEFAULT 0,
    status       VARCHAR(20)   NOT NULL DEFAULT 'draft',  -- draft | confirmed | cancelled
    created_by   UUID          REFERENCES users(id),
    confirmed_by UUID          REFERENCES users(id),
    confirmed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_barang_keluar_gudang  ON barang_keluar(gudang_id);
CREATE INDEX idx_barang_keluar_tanggal ON barang_keluar(tanggal);
CREATE INDEX idx_barang_keluar_status  ON barang_keluar(status);

CREATE TABLE barang_keluar_detail (
    id               UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    barang_keluar_id UUID          NOT NULL REFERENCES barang_keluar(id) ON DELETE CASCADE,
    barang_id        UUID          NOT NULL REFERENCES barang(id),
    jumlah           INT           NOT NULL CHECK (jumlah > 0),
    harga_satuan     NUMERIC(15,2) NOT NULL DEFAULT 0,
    subtotal         NUMERIC(15,2) GENERATED ALWAYS AS (jumlah * harga_satuan) STORED
);

-- ----------------------------------------------------------
--  STOK OPNAME (Stock Adjustment)
-- ----------------------------------------------------------
CREATE TABLE stok_opname (
    id           UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    nomor        VARCHAR(50)  NOT NULL UNIQUE,
    gudang_id    UUID         NOT NULL REFERENCES gudang(id),
    tanggal      DATE         NOT NULL DEFAULT CURRENT_DATE,
    catatan      TEXT,
    status       VARCHAR(20)  NOT NULL DEFAULT 'draft',
    created_by   UUID         REFERENCES users(id),
    confirmed_by UUID         REFERENCES users(id),
    confirmed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE stok_opname_detail (
    id              UUID  PRIMARY KEY DEFAULT uuid_generate_v4(),
    stok_opname_id  UUID  NOT NULL REFERENCES stok_opname(id) ON DELETE CASCADE,
    barang_id       UUID  NOT NULL REFERENCES barang(id),
    stok_sistem     INT   NOT NULL DEFAULT 0,
    stok_fisik      INT   NOT NULL DEFAULT 0,
    selisih         INT   GENERATED ALWAYS AS (stok_fisik - stok_sistem) STORED
);

-- ----------------------------------------------------------
--  MUTASI STOK LOG  (audit trail semua pergerakan stok)
-- ----------------------------------------------------------
CREATE TABLE mutasi_stok (
    id            UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    barang_id     UUID          NOT NULL REFERENCES barang(id),
    gudang_id     UUID          NOT NULL REFERENCES gudang(id),
    tipe          VARCHAR(20)   NOT NULL,   -- masuk | keluar | opname | transfer
    referensi_id  UUID,                     -- ID dari transaksi sumber
    referensi_no  VARCHAR(50),
    jumlah        INT           NOT NULL,   -- positif = masuk, negatif = keluar
    stok_sebelum  INT           NOT NULL,
    stok_sesudah  INT           NOT NULL,
    created_by    UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_mutasi_stok_barang ON mutasi_stok(barang_id);
CREATE INDEX idx_mutasi_stok_gudang ON mutasi_stok(gudang_id);
