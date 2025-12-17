package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/ncostamagna/go-graph-database/internal/models"
	"github.com/ncostamagna/go-graph-database/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
	user := &models.User{
		ID:       uuid.New().String(),
		Username: req.Username,
		Name:     req.Name,
		Email:    req.Email,
	}

	err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	return s.repo.GetByUsername(ctx, username)
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]*models.User, error) {
	return s.repo.GetAll(ctx)
}

type MovieService struct {
	repo *repository.MovieRepository
}

func NewMovieService(repo *repository.MovieRepository) *MovieService {
	return &MovieService{repo: repo}
}

func (s *MovieService) CreateMovie(ctx context.Context, req *models.CreateMovieRequest) (*models.Movie, error) {
	movie := &models.Movie{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Year:        req.Year,
		Genres:      req.Genres,
		Director:    req.Director,
		Description: req.Description,
	}

	err := s.repo.Create(ctx, movie, req.Actors)
	if err != nil {
		return nil, err
	}

	return movie, nil
}

func (s *MovieService) GetMovie(ctx context.Context, id string) (*models.Movie, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MovieService) GetAllMovies(ctx context.Context) ([]*models.Movie, error) {
	return s.repo.GetAll(ctx)
}

func (s *MovieService) GetMoviesByGenre(ctx context.Context, genre string) ([]*models.Movie, error) {
	return s.repo.GetByGenre(ctx, genre)
}

func (s *MovieService) RateMovie(ctx context.Context, userID, movieID string, ratingValue float64) error {
	rating := &models.Rating{
		UserID:  userID,
		MovieID: movieID,
		Rating:  ratingValue,
	}

	return s.repo.RateMovie(ctx, rating)
}

func (s *MovieService) GetUserRatings(ctx context.Context, userID string) ([]*models.Rating, error) {
	return s.repo.GetUserRatings(ctx, userID)
}

type RecommendationService struct {
	repo *repository.RecommendationRepository
}

func NewRecommendationService(repo *repository.RecommendationRepository) *RecommendationService {
	return &RecommendationService{repo: repo}
}

func (s *RecommendationService) GetCollaborativeRecommendations(ctx context.Context, userID string, limit int) ([]*models.RecommendationResponse, error) {
	return s.repo.CollaborativeFiltering(ctx, userID, limit)
}

func (s *RecommendationService) GetContentBasedRecommendations(ctx context.Context, userID string, limit int) ([]*models.RecommendationResponse, error) {
	return s.repo.ContentBased(ctx, userID, limit)
}

func (s *RecommendationService) GetSimilarMovies(ctx context.Context, movieID string, limit int) ([]*models.Movie, error) {
	return s.repo.SimilarMovies(ctx, movieID, limit)
}

func (s *RecommendationService) GetTrendingMovies(ctx context.Context, limit int) ([]*models.Movie, error) {
	return s.repo.TrendingMovies(ctx, limit)
}