package services

import (
	"bookstore/models"
	"bookstore/repository"
	"errors"
)

type AddressService struct {
	addressRepo *repository.AddressRepository
}

func NewAddressService(addressRepo *repository.AddressRepository) *AddressService {
	return &AddressService{addressRepo: addressRepo}
}

func (s *AddressService) GetByUserID(userID uint) ([]models.Address, error) {
	return s.addressRepo.GetByUserID(userID)
}

func (s *AddressService) GetByID(id uint) (*models.Address, error) {
	return s.addressRepo.GetByID(id)
}

func (s *AddressService) Create(address *models.Address) error {
	if address.IsDefault {
		// Unset default for other addresses
		if err := s.addressRepo.UnsetDefault(address.UserID); err != nil {
			return err
		}
	}
	return s.addressRepo.Create(address)
}

func (s *AddressService) Update(id uint, userID uint, address *models.Address) error {
	existing, err := s.addressRepo.GetByID(id)
	if err != nil {
		return errors.New("address not found")
	}

	if existing.UserID != userID {
		return errors.New("access denied")
	}

	address.ID = id

	if address.IsDefault {
		// Unset default for other addresses
		if err := s.addressRepo.UnsetDefault(userID); err != nil {
			return err
		}
	}

	return s.addressRepo.Update(address)
}

func (s *AddressService) Delete(id uint, userID uint) error {
	existing, err := s.addressRepo.GetByID(id)
	if err != nil {
		return errors.New("address not found")
	}

	if existing.UserID != userID {
		return errors.New("access denied")
	}

	return s.addressRepo.Delete(id)
}

func (s *AddressService) SetDefault(id uint, userID uint) error {
	existing, err := s.addressRepo.GetByID(id)
	if err != nil {
		return errors.New("address not found")
	}

	if existing.UserID != userID {
		return errors.New("access denied")
	}

	// Unset default for all addresses
	if err := s.addressRepo.UnsetDefault(userID); err != nil {
		return err
	}

	// Set this address as default
	existing.IsDefault = true
	return s.addressRepo.Update(existing)
}
