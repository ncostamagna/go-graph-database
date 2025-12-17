# 🎬 Movie Recommendation System

A complete movie recommendation backend built with **Golang** and **Neo4j** graph database, featuring collaborative filtering and content-based recommendations.

## 🚀 Features

- **User Management** - Create and manage users
- **Movie Catalog** - Store movies with genres, directors, and actors
- **Rating System** - Users can rate movies (1-5 stars)
- **Collaborative Filtering** - "Users who liked what you liked also liked..."
- **Content-Based Recommendations** - Based on genres and actors
- **Similar Movies** - Find movies similar to ones you love
- **Trending Movies** - Discover popular highly-rated films

## 🛠 Tech Stack

- **Backend**: Go 1.21+ with Gin framework
- **Database**: Neo4j 5.15.0
- **Containerization**: Docker & Docker Compose

## 📋 Prerequisites

- Docker & Docker Compose installed
- Go 1.21+ (for local development)

## 🏃 Quick Start

### 1. Clone and Setup

```bash
git clone <your-repo-url>
cd movie-recommendation-system
```

### 2. Start Services

```bash
docker-compose up -d
```

This will start:
- Neo4j on ports 7474 (HTTP) and 7687 (Bolt)
- API server on port 8080

### 3. Load Sample Data

Open Neo4j Browser at http://localhost:7474 (username: `neo4j`, password: `password123`)

Copy and paste the contents of `scripts/seed_data.cypher` into the query editor and run it.

### 4. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Get all movies
curl http://localhost:8080/api/v1/movies

# Get recommendations for Alice
curl http://localhost:8080/api/v1/recommendations/collaborative/user1
```

## 📡 API Endpoints

### Users

- `POST /api/v1/users` - Create a new user
- `GET /api/v1/users` - Get all users
- `GET /api/v1/users/:id` - Get user by ID
- `GET /api/v1/users/username/:username` - Get user by username
- `GET /api/v1/users/:userId/ratings` - Get user's ratings

### Movies

- `POST /api/v1/movies` - Create a new movie
- `GET /api/v1/movies` - Get all movies
- `GET /api/v1/movies/:id` - Get movie by ID
- `GET /api/v1/movies/genre/:genre` - Get movies by genre
- `POST /api/v1/movies/:movieId/rate/:userId` - Rate a movie
- `GET /api/v1/movies/:movieId/similar` - Get similar movies

### Recommendations

- `GET /api/v1/recommendations/collaborative/:userId?limit=10` - Collaborative filtering
- `GET /api/v1/recommendations/content/:userId?limit=10` - Content-based recommendations
- `GET /api/v1/recommendations/trending?limit=10` - Trending movies

## 💡 Example Usage

### Create a User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### Create a Movie

```bash
curl -X POST http://localhost:8080/api/v1/movies \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Godfather",
    "year": 1972,
    "genres": ["Crime", "Drama"],
    "director": "Francis Ford Coppola",
    "description": "The aging patriarch of an organized crime dynasty transfers control to his son",
    "actors": ["Marlon Brando", "Al Pacino"]
  }'
```

### Rate a Movie

```bash
curl -X POST http://localhost:8080/api/v1/movies/movie1/rate/user1 \
  -H "Content-Type: application/json" \
  -d '{
    "rating": 4.5
  }'
```

### Get Collaborative Recommendations

```bash
curl http://localhost:8080/api/v1/recommendations/collaborative/user1?limit=5
```

Response:
```json
[
  {
    "movie": {
      "id": "movie2",
      "title": "The Matrix",
      "year": 1999,
      "genres": ["Sci-Fi", "Action"],
      "director": "The Wachowskis",
      "description": "A computer hacker learns about the true nature of reality"
    },
    "score": 22.5,
    "reason": "Users with similar taste loved this"
  }
]
```

## 🎯 Recommendation Algorithms

### 1. Collaborative Filtering
Finds users with similar rating patterns and recommends movies they liked.

**Algorithm:**
1. Find movies you rated highly (4+ stars)
2. Find other users who also rated those movies highly
3. Find movies those similar users liked that you haven't seen
4. Score = (number of similar users) × (average rating)

### 2. Content-Based Filtering
Recommends movies similar to ones you've enjoyed based on genres and actors.

**Algorithm:**
1. Find movies you rated highly
2. Identify their genres and actors
3. Find other movies with matching genres/actors
4. Score = (genre matches × 2) + (actor matches × 3)

### 3. Similar Movies
Finds movies similar to a specific movie based on shared genres and cast.

### 4. Trending
Returns highest-rated movies with minimum 3 ratings.

## 🗂 Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Neo4j connection
│   ├── models/          # Data models
│   ├── repository/      # Database queries
│   ├── service/         # Business logic
│   └── handlers/        # HTTP handlers
├── scripts/             # Database seed scripts
├── docker-compose.yml
├── Dockerfile
└── README.md
```

## 🔍 Neo4j Graph Model

```
(User)-[:RATED {rating, timestamp}]->(Movie)
(Movie)-[:IN_GENRE]->(Genre)
(Actor)-[:ACTED_IN]->(Movie)
```

## 🧪 Development

### Run Locally (without Docker)

```bash
# Start Neo4j (via Docker)
docker run -d \
  --name neo4j \
  -p 7474:7474 -p 7687:7687 \
  -e NEO4J_AUTH=neo4j/password123 \
  neo4j:5.15.0

# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go
```

### Run Tests

```bash
go test ./...
```

## 📊 Neo4j Browser

Access Neo4j Browser at http://localhost:7474

**Credentials:**
- Username: `neo4j`
- Password: `password123`

**Useful Queries:**

```cypher
// View the graph
MATCH (n) RETURN n LIMIT 100

// Find all movies with their genres
MATCH (m:Movie)-[:IN_GENRE]->(g:Genre)
RETURN m.title, collect(g.name) as genres

// Find users who rated movies highly
MATCH (u:User)-[r:RATED]->(m:Movie)
WHERE r.rating >= 4.0
RETURN u.name, m.title, r.rating
ORDER BY r.rating DESC

// Find collaborative filtering candidates for a user
MATCH (me:User {username: 'alice'})-[r1:RATED]->(m:Movie)<-[r2:RATED]-(other:User)
WHERE r1.rating >= 4.0 AND r2.rating >= 4.0
RETURN other.name, COUNT(m) as sharedMovies
ORDER BY sharedMovies DESC
```

## 🛑 Stopping the Application

```bash
docker-compose down

# Remove volumes (deletes all data)
docker-compose down -v
```

## 🎓 Learning Outcomes

This project demonstrates:
- Graph database modeling and querying
- Neo4j with Golang integration
- Recommendation algorithm implementation
- RESTful API design with Gin
- Docker containerization
- Repository pattern
- Clean architecture principles

## 📝 Notes

- The system uses in-memory Neo4j (data persists in Docker volumes)
- For production, use Neo4j Enterprise with clustering
- Add authentication/authorization for production use
- Consider caching frequently accessed recommendations
- Implement rate limiting for API endpoints

## 🤝 Contributing

Feel free to submit issues and pull requests!

## 📄 License

MIT License