package repository

import (
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	FindByEmail(email string) (*model.User, error)
	FindByID(id string) (*model.User, error)
	Create(user *model.User) (*model.User, error)
	ExistsEmail(email string) (bool, error)
	FindByRoleID(roleID int) ([]model.User, error)
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	user := &model.User{}
	query := `
		SELECT u.id, u.name, u.email, u.password, u.role_id, u.is_active,
		       u.created_at, u.updated_at, ro.name AS role_name
		FROM users u
		JOIN roles ro ON ro.id = u.role_id
		WHERE u.email = $1
		LIMIT 1`
	if err := r.db.Get(user, query, email); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindByID(id string) (*model.User, error) {
	user := &model.User{}
	query := `
		SELECT u.id, u.name, u.email, u.password, u.role_id, u.is_active,
		       u.created_at, u.updated_at, ro.name AS role_name
		FROM users u
		JOIN roles ro ON ro.id = u.role_id
		WHERE u.id = $1
		LIMIT 1`
	if err := r.db.Get(user, query, id); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) Create(user *model.User) (*model.User, error) {
	query := `
		INSERT INTO users (name, email, password, role_id)
		VALUES (:name, :email, :password, :role_id)
		RETURNING id, name, email, role_id, is_active, created_at, updated_at`

	rows, err := r.db.NamedQuery(query, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	created := &model.User{}
	if rows.Next() {
		if err := rows.StructScan(created); err != nil {
			return nil, err
		}
	}
	return created, nil
}

func (r *userRepository) ExistsEmail(email string) (bool, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM users WHERE email = $1", email)
	return count > 0, err
}

func (r *userRepository) FindByRoleID(roleID int) ([]model.User, error) {
	var users []model.User
	err := r.db.Select(&users, `
		SELECT id, name, email, role_id, is_active FROM users 
		WHERE role_id = $1 AND is_active = TRUE`, roleID)
	return users, err
}
