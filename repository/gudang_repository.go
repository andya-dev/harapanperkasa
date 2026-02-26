package repository

import (
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type GudangRepository interface {
	FindAll() ([]model.Gudang, error)
	FindByID(id string) (*model.Gudang, error)
	FindByKode(kode string) (*model.Gudang, error)
	Create(g *model.Gudang) (*model.Gudang, error)
	Update(g *model.Gudang) (*model.Gudang, error)
	Delete(id string) error
}

type gudangRepository struct{ db *sqlx.DB }

func NewGudangRepository(db *sqlx.DB) GudangRepository {
	return &gudangRepository{db: db}
}

func (r *gudangRepository) FindAll() ([]model.Gudang, error) {
	var list []model.Gudang
	err := r.db.Select(&list, `SELECT * FROM gudang ORDER BY created_at DESC`)
	return list, err
}

func (r *gudangRepository) FindByID(id string) (*model.Gudang, error) {
	g := &model.Gudang{}
	err := r.db.Get(g, `SELECT * FROM gudang WHERE id = $1`, id)
	return g, err
}

func (r *gudangRepository) FindByKode(kode string) (*model.Gudang, error) {
	g := &model.Gudang{}
	err := r.db.Get(g, `SELECT * FROM gudang WHERE kode = $1`, kode)
	return g, err
}

func (r *gudangRepository) Create(g *model.Gudang) (*model.Gudang, error) {
	query := `
		INSERT INTO gudang (kode, nama, alamat, kota, created_by)
		VALUES (:kode, :nama, :alamat, :kota, :created_by)
		RETURNING *`
	rows, err := r.db.NamedQuery(query, g)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	created := &model.Gudang{}
	if rows.Next() {
		if err := rows.StructScan(created); err != nil {
			return nil, err
		}
	}
	return created, nil
}

func (r *gudangRepository) Update(g *model.Gudang) (*model.Gudang, error) {
	query := `
		UPDATE gudang SET nama=:nama, alamat=:alamat, kota=:kota, is_active=:is_active,
		updated_at=NOW()
		WHERE id=:id RETURNING *`
	rows, err := r.db.NamedQuery(query, g)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	updated := &model.Gudang{}
	if rows.Next() {
		_ = rows.StructScan(updated)
	}
	return updated, nil
}

func (r *gudangRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM gudang WHERE id = $1`, id)
	return err
}
