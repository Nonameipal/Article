CREATE TABLE article_like ( 
    article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    created_by  VARCHAR(225) NOT NULL REFERENCES users(login) ON DELETE BIGINT,
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (article_id, creaated_by)

 );