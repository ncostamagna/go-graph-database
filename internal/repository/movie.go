package repository

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/ncostamagna/go-graph-database/internal/models"
)

type MovieRepository struct {
	driver neo4j.DriverWithContext
}

func NewMovieRepository(driver neo4j.DriverWithContext) *MovieRepository {
	return &MovieRepository{driver: driver}
}

func (r *MovieRepository) Create(ctx context.Context, movie *models.Movie, actors []string) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		// Create movie
		movieQuery := `
			CREATE (m:Movie {
				id: $id,
				title: $title,
				year: $year,
				director: $director,
				description: $description
			})
		`
		_, err := tx.Run(ctx, movieQuery, map[string]any{
			"id":          movie.ID,
			"title":       movie.Title,
			"year":        movie.Year,
			"director":    movie.Director,
			"description": movie.Description,
		})
		if err != nil {
			return nil, err
		}

		// Link genres
		for _, genre := range movie.Genres {
			genreQuery := `
				MATCH (m:Movie {id: $movieId})
				MERGE (g:Genre {name: $genre})
				MERGE (m)-[:IN_GENRE]->(g)
			`
			_, err = tx.Run(ctx, genreQuery, map[string]any{
				"movieId": movie.ID,
				"genre":   genre,
			})
			if err != nil {
				return nil, err
			}
		}

		// Link actors
		for _, actorName := range actors {
			actorQuery := `
				MATCH (m:Movie {id: $movieId})
				MERGE (a:Actor {name: $actorName})
				MERGE (a)-[:ACTED_IN]->(m)
			`
			_, err = tx.Run(ctx, actorQuery, map[string]any{
				"movieId":   movie.ID,
				"actorName": actorName,
			})
			if err != nil {
				return nil, err
			}
		}

		return nil, nil
	})

	return err
}

func (r *MovieRepository) GetByID(ctx context.Context, id string) (*models.Movie, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (m:Movie {id: $id})
		OPTIONAL MATCH (m)-[:IN_GENRE]->(g:Genre)
		OPTIONAL MATCH (m)<-[r:RATED]-()
		RETURN m.id as id, m.title as title, m.year as year, 
		       m.director as director, m.description as description,
		       collect(DISTINCT g.name) as genres,
		       avg(r.rating) as avgRating
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"id": id})
		if err != nil {
			return nil, err
		}

		if result.Next(ctx) {
			record := result.Record()
			
			genres := []string{}
			if genresList, ok := record.Get("genres"); ok {
				if genresSlice, ok := genresList.([]interface{}); ok {
					for _, g := range genresSlice {
						if genreStr, ok := g.(string); ok && genreStr != "" {
							genres = append(genres, genreStr)
						}
					}
				}
			}

			avgRating := 0.0
			if rating, ok := record.Get("avgRating"); ok && rating != nil {
				avgRating = rating.(float64)
			}

			return &models.Movie{
				ID:            record.Values[0].(string),
				Title:         record.Values[1].(string),
				Year:          int(record.Values[2].(int64)),
				Director:      record.Values[3].(string),
				Description:   record.Values[4].(string),
				Genres:        genres,
				AverageRating: avgRating,
			}, nil
		}

		return nil, fmt.Errorf("movie not found")
	})

	if err != nil {
		return nil, err
	}

	return result.(*models.Movie), nil
}

func (r *MovieRepository) GetAll(ctx context.Context) ([]*models.Movie, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (m:Movie)
		OPTIONAL MATCH (m)-[:IN_GENRE]->(g:Genre)
		OPTIONAL MATCH (m)<-[r:RATED]-()
		RETURN m.id as id, m.title as title, m.year as year,
		       m.director as director, m.description as description,
		       collect(DISTINCT g.name) as genres,
		       avg(r.rating) as avgRating
		ORDER BY m.title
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

		movies := make([]*models.Movie, 0, len(records))
		for _, record := range records {
			genres := []string{}
			if genresList, ok := record.Get("genres"); ok {
				if genresSlice, ok := genresList.([]interface{}); ok {
					for _, g := range genresSlice {
						if genreStr, ok := g.(string); ok && genreStr != "" {
							genres = append(genres, genreStr)
						}
					}
				}
			}

			avgRating := 0.0
			if rating, ok := record.Get("avgRating"); ok && rating != nil {
				avgRating = rating.(float64)
			}

			movies = append(movies, &models.Movie{
				ID:            record.Values[0].(string),
				Title:         record.Values[1].(string),
				Year:          int(record.Values[2].(int64)),
				Director:      record.Values[3].(string),
				Description:   record.Values[4].(string),
				Genres:        genres,
				AverageRating: avgRating,
			})
		}

		return movies, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.Movie), nil
}

func (r *MovieRepository) GetByGenre(ctx context.Context, genre string) ([]*models.Movie, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (m:Movie)-[:IN_GENRE]->(g:Genre {name: $genre})
		OPTIONAL MATCH (m)-[:IN_GENRE]->(otherG:Genre)
		OPTIONAL MATCH (m)<-[r:RATED]-()
		RETURN m.id as id, m.title as title, m.year as year,
		       m.director as director, m.description as description,
		       collect(DISTINCT otherG.name) as genres,
		       avg(r.rating) as avgRating
		ORDER BY m.title
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"genre": genre})
		if err != nil {
			return nil, err
		}

		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}

		movies := make([]*models.Movie, 0, len(records))
		for _, record := range records {
			genres := []string{}
			if genresList, ok := record.Get("genres"); ok {
				if genresSlice, ok := genresList.([]interface{}); ok {
					for _, g := range genresSlice {
						if genreStr, ok := g.(string); ok && genreStr != "" {
							genres = append(genres, genreStr)
						}
					}
				}
			}

			avgRating := 0.0
			if rating, ok := record.Get("avgRating"); ok && rating != nil {
				avgRating = rating.(float64)
			}

			movies = append(movies, &models.Movie{
				ID:            record.Values[0].(string),
				Title:         record.Values[1].(string),
				Year:          int(record.Values[2].(int64)),
				Director:      record.Values[3].(string),
				Description:   record.Values[4].(string),
				Genres:        genres,
				AverageRating: avgRating,
			})
		}

		return movies, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.Movie), nil
}

func (r *MovieRepository) RateMovie(ctx context.Context, rating *models.Rating) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (u:User {id: $userId})
		MATCH (m:Movie {id: $movieId})
		MERGE (u)-[r:RATED]->(m)
		SET r.rating = $rating, r.timestamp = timestamp()
		RETURN r
	`

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		a, err := tx.Run(ctx, query, map[string]any{
			"userId":  rating.UserID,
			"movieId": rating.MovieID,
			"rating":  rating.Rating,
		})
		fmt.Println(a)
		fmt.Println(err)
		return nil, err
	})

	return err
}

func (r *MovieRepository) GetUserRatings(ctx context.Context, userID string) ([]*models.Rating, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (u:User {id: $userId})-[r:RATED]->(m:Movie)
		RETURN u.id as userId, m.id as movieId, r.rating as rating, r.timestamp as timestamp
		ORDER BY r.timestamp DESC
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"userId": userID})
		if err != nil {
			return nil, err
		}

		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}

		ratings := make([]*models.Rating, 0, len(records))
		for _, record := range records {
			ratings = append(ratings, &models.Rating{
				UserID:    record.Values[0].(string),
				MovieID:   record.Values[1].(string),
				Rating:    record.Values[2].(float64),
				Timestamp: record.Values[3].(int64),
			})
		}

		return ratings, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.Rating), nil
}