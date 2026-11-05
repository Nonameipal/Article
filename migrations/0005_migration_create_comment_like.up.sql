CREATE TABLE comment_like ( 
    comment_id BIGINT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    created_by VARCHAR(225) NOT NULL REFERENCES users(login) ON DELETE BIGINT CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (comment_id, creted_by)
);