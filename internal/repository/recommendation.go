package repository

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/ncostamagna/go-graph-database/internal/models"
)

type RecommendationRepository struct {
	driver neo4j.DriverWithContext
}

func NewRecommendationRepository(driver neo4j.DriverWithContext) *RecommendationRepository {
	return &RecommendationRepository{driver: driver}
}

// CollaborativeFiltering - Recommend movies based on similar users' ratings
// "Users who liked what you liked also liked..."
func (r *RecommendationRepository) CollaborativeFiltering(ctx context.Context, userID string, limit int) ([]*models.RecommendationResponse, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		// Find users who rated movies I rated highly (4+ stars)
		MATCH (me:User {id: $userId})-[myRating:RATED]->(m:Movie)
		WHERE myRating.rating >= 4.0
		
		// Find other users who also rated those movies highly
		MATCH (other:User)-[otherRating:RATED]->(m)
		WHERE other <> me AND otherRating.rating >= 4.0
		
		// Find movies those similar users liked that I haven't seen
		MATCH (other)-[rec:RATED]->(recommendation:Movie)
		WHERE NOT (me)-[:RATED]->(recommendation) AND rec.rating >= 4.0
		
		// Get movie details
		OPTIONAL MATCH (recommendation)-[:IN_GENRE]->(g:Genre)
		
		// Calculate recommendation score
		WITH recommendation, 
		     COUNT(DISTINCT other) as similarUsers,
		     AVG(rec.rating) as avgRating,
		     collect(DISTINCT g.name) as genres
		
		RETURN recommendation.id as id,
		       recommendation.title as title,
		       recommendation.year as year,
		       recommendation.director as director,
		       recommendation.description as description,
		       genres,
		       (similarUsers * avgRating) as score
		ORDER BY score DESC
		LIMIT $limit
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{
			"userId": userID,
			"limit":  limit,
		})
		if err != nil {
			return nil, err
		}

		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}

		recommendations := make([]*models.RecommendationResponse, 0, len(records))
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

			score := 0.0
			if s, ok := record.Get("score"); ok && s != nil {
				score = s.(float64)
			}

			recommendations = append(recommendations, &models.RecommendationResponse{
				Movie: models.Movie{
					ID:          record.Values[0].(string),
					Title:       record.Values[1].(string),
					Year:        int(record.Values[2].(int64)),
					Director:    record.Values[3].(string),
					Description: record.Values[4].(string),
					Genres:      genres,
				},
				Score:  score,
				Reason: "Users with similar taste loved this",
			})
		}

		return recommendations, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.RecommendationResponse), nil
}

// ContentBased - Recommend movies based on genres and actors of movies user liked
func (r *RecommendationRepository) ContentBased(ctx context.Context, userID string, limit int) ([]*models.RecommendationResponse, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		// Find movies I rated highly
		MATCH (me:User {id: $userId})-[r:RATED]->(liked:Movie)
		WHERE r.rating >= 4.0
		
		// Find their genres and actors
		MATCH (liked)-[:IN_GENRE]->(g:Genre)
		OPTIONAL MATCH (a:Actor)-[:ACTED_IN]->(liked)
		
		// Find other movies with same genres or actors
		MATCH (recommendation:Movie)-[:IN_GENRE]->(g)
		WHERE NOT (me)-[:RATED]->(recommendation)
		
		// Get recommendation details
		OPTIONAL MATCH (recommendation)-[:IN_GENRE]->(recGenre:Genre)
		OPTIONAL MATCH (actorMatch:Actor)-[:ACTED_IN]->(recommendation)
		WHERE actorMatch.name IN collect(DISTINCT a.name)
		
		// Calculate score based on genre and actor matches
		WITH recommendation,
		     COUNT(DISTINCT g) as genreMatches,
		     COUNT(DISTINCT actorMatch) as actorMatches,
		     collect(DISTINCT recGenre.name) as genres
		
		RETURN recommendation.id as id,
		       recommendation.title as title,
		       recommendation.year as year,
		       recommendation.director as director,
		       recommendation.description as description,
		       genres,
		       (genreMatches * 2 + actorMatches * 3) as score
		ORDER BY score DESC
		LIMIT $limit
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{
			"userId": userID,
			"limit":  limit,
		})
		if err != nil {
			return nil, err
		}

		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}

		recommendations := make([]*models.RecommendationResponse, 0, len(records))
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

			score := 0.0
			if s, ok := record.Get("score"); ok && s != nil {
				if scoreInt, ok := s.(int64); ok {
					score = float64(scoreInt)
				} else if scoreFloat, ok := s.(float64); ok {
					score = scoreFloat
				}
			}

			recommendations = append(recommendations, &models.RecommendationResponse{
				Movie: models.Movie{
					ID:          record.Values[0].(string),
					Title:       record.Values[1].(string),
					Year:        int(record.Values[2].(int64)),
					Director:    record.Values[3].(string),
					Description: record.Values[4].(string),
					Genres:      genres,
				},
				Score:  score,
				Reason: "Similar to movies you loved",
			})
		}

		return recommendations, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.RecommendationResponse), nil
}

// SimilarMovies - Find movies similar to a specific movie (by genre and actors)
func (r *RecommendationRepository) SimilarMovies(ctx context.Context, movieID string, limit int) ([]*models.Movie, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (m:Movie {id: $movieId})
		MATCH (m)-[:IN_GENRE]->(g:Genre)<-[:IN_GENRE]-(similar:Movie)
		WHERE m <> similar
		
		OPTIONAL MATCH (a:Actor)-[:ACTED_IN]->(m)
		OPTIONAL MATCH (a)-[:ACTED_IN]->(similar)
		
		OPTIONAL MATCH (similar)-[:IN_GENRE]->(simGenre:Genre)
		
		WITH similar,
		     COUNT(DISTINCT g) as genreMatches,
		     COUNT(DISTINCT a) as actorMatches,
		     collect(DISTINCT simGenre.name) as genres
		
		RETURN similar.id as id,
		       similar.title as title,
		       similar.year as year,
		       similar.director as director,
		       similar.description as description,
		       genres,
		       (genreMatches * 2 + actorMatches * 3) as score
		ORDER BY score DESC
		LIMIT $limit
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{
			"movieId": movieID,
			"limit":   limit,
		})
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

			movies = append(movies, &models.Movie{
				ID:          record.Values[0].(string),
				Title:       record.Values[1].(string),
				Year:        int(record.Values[2].(int64)),
				Director:    record.Values[3].(string),
				Description: record.Values[4].(string),
				Genres:      genres,
			})
		}

		return movies, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*models.Movie), nil
}

// TrendingMovies - Get movies with highest average ratings and most ratings
func (r *RecommendationRepository) TrendingMovies(ctx context.Context, limit int) ([]*models.Movie, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	query := `
		MATCH (m:Movie)<-[r:RATED]-()
		WITH m, AVG(r.rating) as avgRating, COUNT(r) as ratingCount
		WHERE ratingCount >= 3
		
		OPTIONAL MATCH (m)-[:IN_GENRE]->(g:Genre)
		
		RETURN m.id as id,
		       m.title as title,
		       m.year as year,
		       m.director as director,
		       m.description as description,
		       collect(DISTINCT g.name) as genres,
		       avgRating
		ORDER BY avgRating DESC, ratingCount DESC
		LIMIT $limit
	`

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		result, err := tx.Run(ctx, query, map[string]any{"limit": limit})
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