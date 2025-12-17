// Clear existing data
MATCH (n) DETACH DELETE n;

// Create Users
CREATE (alice:User {id: 'user1', username: 'alice', name: 'Alice Johnson', email: 'alice@example.com'})
CREATE (bob:User {id: 'user2', username: 'bob', name: 'Bob Smith', email: 'bob@example.com'})
CREATE (charlie:User {id: 'user3', username: 'charlie', name: 'Charlie Brown', email: 'charlie@example.com'})
CREATE (diana:User {id: 'user4', username: 'diana', name: 'Diana Prince', email: 'diana@example.com'})
CREATE (eve:User {id: 'user5', username: 'eve', name: 'Eve Martinez', email: 'eve@example.com'})

// Create Movies
CREATE (inception:Movie {
  id: 'movie1',
  title: 'Inception',
  year: 2010,
  director: 'Christopher Nolan',
  description: 'A thief who steals corporate secrets through dream-sharing technology'
})

CREATE (matrix:Movie {
  id: 'movie2',
  title: 'The Matrix',
  year: 1999,
  director: 'The Wachowskis',
  description: 'A computer hacker learns about the true nature of reality'
})

CREATE (interstellar:Movie {
  id: 'movie3',
  title: 'Interstellar',
  year: 2014,
  director: 'Christopher Nolan',
  description: 'A team of explorers travel through a wormhole in space'
})

CREATE (darkKnight:Movie {
  id: 'movie4',
  title: 'The Dark Knight',
  year: 2008,
  director: 'Christopher Nolan',
  description: 'Batman faces the Joker in a battle for Gotham City'
})

CREATE (pulpFiction:Movie {
  id: 'movie5',
  title: 'Pulp Fiction',
  year: 1994,
  director: 'Quentin Tarantino',
  description: 'Various interconnected stories of Los Angeles criminals'
})

CREATE (fightClub:Movie {
  id: 'movie6',
  title: 'Fight Club',
  year: 1999,
  director: 'David Fincher',
  description: 'An insomniac office worker forms an underground fight club'
})

CREATE (shawshank:Movie {
  id: 'movie7',
  title: 'The Shawshank Redemption',
  year: 1994,
  director: 'Frank Darabont',
  description: 'Two imprisoned men bond over years, finding redemption'
})

CREATE (goodfellas:Movie {
  id: 'movie8',
  title: 'Goodfellas',
  year: 1990,
  director: 'Martin Scorsese',
  description: 'The story of Henry Hill and his life in the mob'
})

// Create Genres
CREATE (sciFi:Genre {name: 'Sci-Fi'})
CREATE (action:Genre {name: 'Action'})
CREATE (thriller:Genre {name: 'Thriller'})
CREATE (crime:Genre {name: 'Crime'})
CREATE (drama:Genre {name: 'Drama'})

// Create Actors
CREATE (leonardo:Actor {id: 'actor1', name: 'Leonardo DiCaprio'})
CREATE (keanu:Actor {id: 'actor2', name: 'Keanu Reeves'})
CREATE (matthew:Actor {id: 'actor3', name: 'Matthew McConaughey'})
CREATE (christian:Actor {id: 'actor4', name: 'Christian Bale'})
CREATE (brad:Actor {id: 'actor5', name: 'Brad Pitt'})
CREATE (morgan:Actor {id: 'actor6', name: 'Morgan Freeman'})
CREATE (deniro:Actor {id: 'actor7', name: 'Robert De Niro'})

// Link Movies to Genres
CREATE (inception)-[:IN_GENRE]->(sciFi)
CREATE (inception)-[:IN_GENRE]->(action)
CREATE (inception)-[:IN_GENRE]->(thriller)

CREATE (matrix)-[:IN_GENRE]->(sciFi)
CREATE (matrix)-[:IN_GENRE]->(action)

CREATE (interstellar)-[:IN_GENRE]->(sciFi)
CREATE (interstellar)-[:IN_GENRE]->(drama)

CREATE (darkKnight)-[:IN_GENRE]->(action)
CREATE (darkKnight)-[:IN_GENRE]->(crime)
CREATE (darkKnight)-[:IN_GENRE]->(drama)

CREATE (pulpFiction)-[:IN_GENRE]->(crime)
CREATE (pulpFiction)-[:IN_GENRE]->(drama)

CREATE (fightClub)-[:IN_GENRE]->(drama)
CREATE (fightClub)-[:IN_GENRE]->(thriller)

CREATE (shawshank)-[:IN_GENRE]->(drama)

CREATE (goodfellas)-[:IN_GENRE]->(crime)
CREATE (goodfellas)-[:IN_GENRE]->(drama)

// Link Actors to Movies
CREATE (leonardo)-[:ACTED_IN]->(inception)
CREATE (keanu)-[:ACTED_IN]->(matrix)
CREATE (matthew)-[:ACTED_IN]->(interstellar)
CREATE (christian)-[:ACTED_IN]->(darkKnight)
CREATE (brad)-[:ACTED_IN]->(fightClub)
CREATE (morgan)-[:ACTED_IN]->(shawshank)
CREATE (morgan)-[:ACTED_IN]->(darkKnight)
CREATE (deniro)-[:ACTED_IN]->(goodfellas)

// Create Ratings
// Alice loves Nolan movies
CREATE (alice)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(inception)
CREATE (alice)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(interstellar)
CREATE (alice)-[:RATED {rating: 4.5, timestamp: timestamp()}]->(darkKnight)
CREATE (alice)-[:RATED {rating: 3.0, timestamp: timestamp()}]->(pulpFiction)

// Bob loves sci-fi
CREATE (bob)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(matrix)
CREATE (bob)-[:RATED {rating: 4.5, timestamp: timestamp()}]->(inception)
CREATE (bob)-[:RATED {rating: 4.0, timestamp: timestamp()}]->(interstellar)

// Charlie loves crime dramas
CREATE (charlie)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(goodfellas)
CREATE (charlie)-[:RATED {rating: 4.5, timestamp: timestamp()}]->(pulpFiction)
CREATE (charlie)-[:RATED {rating: 4.0, timestamp: timestamp()}]->(darkKnight)

// Diana loves thrillers
CREATE (diana)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(inception)
CREATE (diana)-[:RATED {rating: 4.5, timestamp: timestamp()}]->(fightClub)
CREATE (diana)-[:RATED {rating: 4.0, timestamp: timestamp()}]->(darkKnight)

// Eve loves classics
CREATE (eve)-[:RATED {rating: 5.0, timestamp: timestamp()}]->(shawshank)
CREATE (eve)-[:RATED {rating: 4.5, timestamp: timestamp()}]->(pulpFiction)
CREATE (eve)-[:RATED {rating: 4.0, timestamp: timestamp()}]->(goodfellas)