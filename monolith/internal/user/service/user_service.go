package service

import (
	"context"
	"errors"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	"github.com/google/uuid"
)

type UserService interface {
	Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) (*model.User, error)
	GetProfile(ctx context.Context, id string) (*model.User, error)
}


type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (service *userService) Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	existing, _ := service.repo.FindByEmail(ctx, req.Email)
    if existing != nil {
		return nil, errors.New("User with this email already exists")
	}

	user := &model.User{
		ID: uuid.New().String(),
		FullName: req.FullName,
		Email: req.Email,
		PasswordHash: req.Password, // TODO: Hash the password before storing it
	}

	if err := service.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return service.repo.FindByID(ctx, user.ID)
}

func (service *userService) UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) (*model.User, error) {
	user, err := service.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.FullName = req.FullName

	if err := service.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return service.repo.FindByID(ctx, user.ID)
}

func (service *userService) GetProfile(ctx context.Context, id string) (*model.User, error) {
	return service.repo.FindByID(ctx, id)
}