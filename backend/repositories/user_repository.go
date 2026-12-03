package repositories

import (
	"backend/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	ExistsByEmail(email string) (bool, error)
	//GetUserByEmail(email string) (*models.User, error)
	Create(user *models.User) error
}
//Repository Implementation
type UserRepositoryImpl struct {
	db *gorm.DB
}

func (r *UserRepositoryImpl) ExistsByEmail(email string) (bool, error) {
	//var count int64
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *UserRepositoryImpl) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}
