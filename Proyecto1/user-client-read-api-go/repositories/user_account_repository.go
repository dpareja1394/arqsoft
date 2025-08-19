package repositories

import (
	"gorm.io/gorm"
	"user-client-read-api-go/models"
)

type UserAccountRepository interface {
	GetUserClientAccounts() ([]models.UserAccount, error)
	GetUserAccountById(id uint) (*models.UserAccount, error)
	GetUserAccountByEmail(email string) (*models.UserAccount, error)
}

type userAccountRepositoryImpl struct {
	db *gorm.DB
}

func NewUserAccountRepository(db *gorm.DB) UserAccountRepository {
	return userAccountRepositoryImpl{db: db}
}

func (u userAccountRepositoryImpl) GetUserClientAccounts() ([]models.UserAccount, error) {
	var userAccounts []models.UserAccount
	query := u.db.Table("user_account").
		Where("role_id = 1").Order("id ASC")

	if err := query.Find(&userAccounts).Error; err != nil {
		return nil, err
	}
	return userAccounts, nil
}

func (u userAccountRepositoryImpl) GetUserAccountById(id uint) (*models.UserAccount, error) {
	var userAccount models.UserAccount
	if err := u.db.First(&userAccount, id).Error; err != nil {
		return nil, err
	}
	return &userAccount, nil
}

func (u userAccountRepositoryImpl) GetUserAccountByEmail(email string) (*models.UserAccount, error) {
	var userAccount models.UserAccount
	query := u.db.Where("email = ?", email).First(&userAccount)
	if err := query.Error; err != nil {
		return nil, err
	}
	return &userAccount, nil
}
