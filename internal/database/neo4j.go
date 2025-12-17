package database

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Neo4jDB struct {
	Driver neo4j.DriverWithContext
}

func NewNeo4jDB(uri, username, password string) (*Neo4jDB, error) {
	ctx := context.Background()

	driver, err := neo4j.NewDriverWithContext(
		uri,
		neo4j.BasicAuth(username, password, ""),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create driver: %w", err)
	}

	// Verify connectivity
	if err := driver.VerifyConnectivity(ctx); err != nil {
		return nil, fmt.Errorf("failed to verify connectivity: %w", err)
	}

	fmt.Println("✅ Connected to Neo4j successfully!")

	return &Neo4jDB{Driver: driver}, nil
}

func (db *Neo4jDB) Close(ctx context.Context) error {
	return db.Driver.Close(ctx)
}

func (db *Neo4jDB) CreateConstraints(ctx context.Context) error {
	session := db.Driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	constraints := []string{
		"CREATE CONSTRAINT user_id IF NOT EXISTS FOR (u:User) REQUIRE u.id IS UNIQUE",
		"CREATE CONSTRAINT movie_id IF NOT EXISTS FOR (m:Movie) REQUIRE m.id IS UNIQUE",
		"CREATE INDEX user_username IF NOT EXISTS FOR (u:User) ON (u.username)",
		"CREATE INDEX movie_title IF NOT EXISTS FOR (m:Movie) ON (m.title)",
	}

	for _, constraint := range constraints {
		_, err := session.Run(ctx, constraint, nil)
		if err != nil {
			return fmt.Errorf("failed to create constraint: %w", err)
		}
	}

	fmt.Println("✅ Database constraints and indexes created!")
	return nil
}