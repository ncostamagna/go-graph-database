package models

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

type Movie struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Year        int      `json:"year"`
	Genres      []string `json:"genres"`
	Director    string   `json:"director"`
	Description string   `json:"description"`
	AverageRating float64 `json:"averageRating,omitempty"`
}

type Rating struct {
	UserID    string  `json:"userId"`
	MovieID   string  `json:"movieId"`
	Rating    float64 `json:"rating"` // 1-5 stars
	Timestamp int64   `json:"timestamp"`
}

type Genre struct {
	Name       string `json:"name"`
	MovieCount int    `json:"movieCount,omitempty"`
}

type Actor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

type CreateMovieRequest struct {
	Title       string   `json:"title" binding:"required"`
	Year        int      `json:"year" binding:"required"`
	Genres      []string `json:"genres" binding:"required"`
	Director    string   `json:"director" binding:"required"`
	Description string   `json:"description"`
	Actors      []string `json:"actors"`
}

type RateMovieRequest struct {
	Rating float64 `json:"rating" binding:"required,min=1,max=5"`
}

type RecommendationResponse struct {
	Movie  Movie   `json:"movie"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}