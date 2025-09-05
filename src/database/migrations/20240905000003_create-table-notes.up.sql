CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE notes(
    id          UUID            PRIMARY KEY DEFAULT uuid_generate_v4(),
    title       VARCHAR(200)    NOT NULL,
    body        TEXT            NOT NULL,
    image_url   TEXT,
    owner_id    UUID            NOT NULL,
    created_at  TIMESTAMP       DEFAULT CURRENT_TIMESTAMP  NOT NULL,
    updated_at  TIMESTAMP       DEFAULT CURRENT_TIMESTAMP  NOT NULL,
    deleted_at  TIMESTAMP,
    
    CONSTRAINT fk_notes_owner
        FOREIGN KEY(owner_id) 
        REFERENCES users(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_notes_owner_id ON notes(owner_id);
CREATE INDEX idx_notes_deleted_at ON notes(deleted_at);
CREATE INDEX idx_notes_created_at ON notes(created_at DESC);
