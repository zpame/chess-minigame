CREATE TABLE games (
    id SERIAL PRIMARY KEY,
    board TEXT[][] NOT NULL,
    current_turn VARCHAR(10) NOT NULL DEFAULT 'white',
    status VARCHAR(20) NOT NULL DEFAULT 'ongoing',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE moves (
    id SERIAL PRIMARY KEY,
    game_id INTEGER NOT NULL REFERENCES games(id)
        ON DELETE CASCADE,
    move_number INTEGER NOT NULL,
    from_row INTEGER NOT NULL,
    from_column INTEGER NOT NULL,
    to_row INTEGER NOT NULL,
    to_column INTEGER NOT NULL,
    piece_type VARCHAR(10) NOT NULL,
    piece_color VARCHAR(10) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (game_id, move_number)
);