package service

import (
	"context"
	"errors"
	"time"

	"userapi/db/sqlc"
	"userapi/internal/models"
)

var ErrUserNotFound = errors.New("user not found")

type UserService struct {
	queries *sqlc.Queries
}

func NewUserService(queries *sqlc.Queries) *UserService {
	return &UserService{
		queries: queries,
	}
}

func calculateAge(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()

	// Adjust age if birthday hasn't occurred this year
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}

	return age
}

func (s *UserService) CreateUser(ctx context.Context, name string, dob time.Time) (*models.User, error) {
	dbUser, err := s.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:   int(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (s *UserService) GetUser(ctx context.Context, id int) (*models.User, error) {
	dbUser, err := s.queries.GetUser(ctx, int32(id))
	if err != nil {
		return nil, ErrUserNotFound
	}

	return &models.User{
		ID:   int(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
		Age:  calculateAge(dbUser.Dob),
	}, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]models.User, error) {
	dbUsers, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]models.User, len(dbUsers))
	for i, dbUser := range dbUsers {
		users[i] = models.User{
			ID:   int(dbUser.ID),
			Name: dbUser.Name,
			DOB:  dbUser.Dob,
			Age:  calculateAge(dbUser.Dob),
		}
	}

	return users, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int, name string, dob time.Time) (*models.User, error) {
	dbUser, err := s.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   int32(id),
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, ErrUserNotFound
	}

	return &models.User{
		ID:   int(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	err := s.queries.DeleteUser(ctx, int32(id))
	if err != nil {
		return ErrUserNotFound
	}
	return nil
}