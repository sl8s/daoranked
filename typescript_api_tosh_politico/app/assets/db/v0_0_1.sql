DROP TABLE IF EXISTS country;
DROP TABLE IF EXISTS language;
DROP TABLE IF EXISTS localization;
DROP TABLE IF EXISTS news_day;
DROP TABLE IF EXISTS article;

CREATE TABLE country(
    id VARCHAR(36) NOT NULL DEFAULT gen_random_uuid()::text UNIQUE,
    name VARCHAR NOT NULL,
    locale_code VARCHAR NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE language(
    id VARCHAR(36) NOT NULL DEFAULT gen_random_uuid()::text UNIQUE,
    name VARCHAR NOT NULL,
    language_code VARCHAR NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE localization(
    id VARCHAR(36) NOT NULL DEFAULT gen_random_uuid()::text UNIQUE,
    language_id VARCHAR(36) NOT NULL,
    key VARCHAR NOT NULL,
    value TEXT NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (language_id) REFERENCES language(id) ON DELETE CASCADE
);

CREATE TABLE news_day(
    id VARCHAR(36) NOT NULL DEFAULT gen_random_uuid()::text UNIQUE,
    published_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE article(
    id VARCHAR(36) NOT NULL DEFAULT gen_random_uuid()::text UNIQUE,
    news_day_id VARCHAR(36) NOT NULL,
    language_id VARCHAR(36) NOT NULL,
    country_id VARCHAR(36) NOT NULL,
    published_at TIMESTAMPTZ NOT NULL,
    title VARCHAR NOT NULL,
    description TEXT NOT NULL,
    keywords TEXT NOT NULL,
    snippet TEXT NOT NULL,
    url VARCHAR NOT NULL,
    imageUrl VARCHAR NOT NULL,
    source VARCHAR NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (news_day_id) REFERENCES news_day(id) ON DELETE CASCADE,
    FOREIGN KEY (language_id) REFERENCES language(id) ON DELETE CASCADE,
    FOREIGN KEY (country_id) REFERENCES country(id) ON DELETE CASCADE
);