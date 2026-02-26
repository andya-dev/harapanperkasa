package repository

import (
	"fmt"
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type VehicleRepository interface {
	FindAll(search string) ([]model.Vehicle, error)
	FindByID(id string) (*model.Vehicle, error)
	Create(v *model.Vehicle) (*model.Vehicle, error)
	Update(v *model.Vehicle) (*model.Vehicle, error)
	Delete(id string) error
}

type vehicleRepository struct{ db *sqlx.DB }

func NewVehicleRepository(db *sqlx.DB) VehicleRepository {
	return &vehicleRepository{db: db}
}

func (r *vehicleRepository) FindAll(search string) ([]model.Vehicle, error) {
	var list []model.Vehicle
	err := r.db.Select(&list, `
		SELECT * FROM vehicles
		WHERE is_active = TRUE
		  AND ($1 = '' OR plat_nomor ILIKE '%' || $1 || '%' OR driver ILIKE '%' || $1 || '%')
		ORDER BY plat_nomor`,
		search,
	)
	return list, err
}

func (r *vehicleRepository) FindByID(id string) (*model.Vehicle, error) {
	v := &model.Vehicle{}
	err := r.db.Get(v, `SELECT * FROM vehicles WHERE id = $1`, id)
	return v, err
}

func (r *vehicleRepository) Create(v *model.Vehicle) (*model.Vehicle, error) {
	rows, err := r.db.NamedQuery(`
        INSERT INTO vehicles (plat_nomor, driver, expiry_date, remarks)
        VALUES (:plat_nomor, :driver, :expiry_date, :remarks)
        RETURNING *`, v)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	created := &model.Vehicle{}
	if rows.Next() {
		if err := rows.StructScan(created); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
	}
	return created, nil
}

func (r *vehicleRepository) Update(v *model.Vehicle) (*model.Vehicle, error) {
	rows, err := r.db.NamedQuery(`
        UPDATE vehicles
        SET plat_nomor=:plat_nomor, driver=:driver, is_active=:is_active,
            expiry_date=:expiry_date, remarks=:remarks, updated_at=NOW()
        WHERE id=:id
        RETURNING *`, v)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	updated := &model.Vehicle{}
	if rows.Next() {
		if err := rows.StructScan(updated); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
	}
	return updated, nil
}

func (r *vehicleRepository) Delete(id string) error {
	_, err := r.db.Exec(`UPDATE vehicles SET is_active=FALSE, updated_at=NOW() WHERE id=$1`, id)
	return err
}
