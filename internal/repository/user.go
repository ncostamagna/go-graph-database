package repository

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/ncostamagna/go-graph-database/internal/models"
)

type UserRepository struct {
	driver neo4j.DriverWithContext
}

func NewUserRepository(driver neo4j.DriverWithContext) *UserRepository {
	return &UserRepository{driver: driver}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		CREATE (u:User {
			id: $id,
			username: $username,
			name: $name,
			email: $email
		})
		RETURN u
	`

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"name":     user.Name,
			"email":    user.Email,
		})
		if err != nil {
			return nil, err
		}
		return result.Collect(ctx)
	})

	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (u:User {id: $id})
		RETURN u.id as id, u.username as username, u.name as name, u.email as email
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"id": id})
		if err != nil {
			return nil, err
		}

		if result.Next(ctx) {
			record := result.Record()
			return &models.User{
				ID:       record.Values[0].(string),
				Username: record.Values[1].(string),
				Name:     record.Values[2].(string),
				Email:    record.Values[3].(string),
			}, nil
		}

		return nil, fmt.Errorf("user not found")
	})

	if err != nil {
		return nil, err
	}

	return result.(*models.User), nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (u:User {username: $username})
		RETURN u.id as id, u.username as username, u.name as name, u.email as email
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"username": username})
		if err != nil {
			return nil, err
		}

		if result.Next(ctx) {
			record := result.Record()
			return &models.User{
				ID:       record.Values[0].(string),
				Username: record.Values[1].(string),
				Name:     record.Values[2].(string),
				Email:    record.Values[3].(string),
			}, nil
		}

		return nil, fmt.Errorf("user not found")
	})

	if err != nil {
		return nil, err
	}

	return result.(*models.User), nil
}

func (r *UserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (u:User)
		RETURN u.id as id, u.username as username, u.name as name, u.email as email
		ORDER BY u.name
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}

		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}

		users := make([]*models.User, 0, len(records))
		for _, record := range records {
			users = append(users, &models.User{
				ID:       record.Values[0].(string),
				Username: record.Values[1].(string),
				Name:     record.Values[2].(string),
				Email:    record.Values[3].(string),
			})
		}

		return users, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.User), nil
}