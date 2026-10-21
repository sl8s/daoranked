DROP TABLE IF EXISTS tests;
DROP TABLE IF EXISTS google_users;
DROP TABLE IF EXISTS ips;
DROP TABLE IF EXISTS limits;
DROP TABLE IF EXISTS specializations;
DROP TABLE IF EXISTS equipments;
DROP TABLE IF EXISTS talents;
DROP TABLE IF EXISTS skills;
DROP TABLE IF EXISTS levels;
DROP TABLE IF EXISTS characters;
DROP TABLE IF EXISTS users;

CREATE TABLE tests (
	id varchar(36) NOT NULL,
	iteration bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
	created_at timestamptz NOT NULL,
	name varchar NOT NULL,
	PRIMARY KEY (id)
);
CREATE TABLE users (
	id varchar(36) NOT NULL,
	created_at timestamptz NOT NULL,
	name varchar(12) NOT NULL,
	type_oauth varchar NOT NULL,
	PRIMARY KEY (id)
);
CREATE TABLE google_users (
	id varchar NOT NULL,
	user_id varchar(36) NOT NULL,
	created_at timestamptz NOT NULL, 
	email varchar NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (user_id) REFERENCES users (id)
);
CREATE TABLE ips (
	user_id varchar(36) NOT NULL,
	updated_at timestamptz NOT NULL,
	ip varchar NOT NULL,
	PRIMARY KEY (user_id),
	FOREIGN KEY (user_id) REFERENCES users (id)
);
CREATE TABLE limits (
	user_id varchar(36) NOT NULL,
	updated_at timestamptz NOT NULL,
	number_attempts_uploaded_files int NOT NULL,
	PRIMARY KEY (user_id),
	FOREIGN KEY (user_id) REFERENCES users (id)
);
CREATE TABLE characters (
	id varchar(10) NOT NULL,
	user_id varchar(36) NOT NULL,
	iteration bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
	created_at timestamptz NOT NULL,
	dead_at timestamptz NOT NULL,
	gender_id varchar NOT NULL,
	race_id varchar NOT NULL,
	class_id varchar NOT NULL,
	origin_id varchar NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (user_id) REFERENCES users (id)
);
CREATE TABLE levels (
	id varchar(36) NOT NULL, 
	character_id varchar(10) NOT NULL,
	created_at timestamptz NOT NULL,
	level int NOT NULL,
	experience int NOT NULL,
	money int NOT NULL,
	hp int NOT NULL,
	stamina int NOT NULL,
	strength int NOT NULL,
	strength_modifier int NOT NULL,
	dexterity int NOT NULL,
	dexterity_modifier int NOT NULL,
	willpower int NOT NULL,
	willpower_modifier int NOT NULL,
	magic int NOT NULL,
	magic_modifier int NOT NULL,
	cunning int NOT NULL,
	cunning_modifier int NOT NULL,
	physique int NOT NULL,
	physique_modifier int NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (character_id) REFERENCES characters (id)
);
CREATE TABLE specializations (
	id varchar(36) NOT NULL,
	character_id varchar(10) NOT NULL,
	reference_id varchar NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (character_id) REFERENCES characters (id)
);
CREATE TABLE equipments (
	id varchar(36) NOT NULL,
	level_id varchar(36) NOT NULL,
	reference_id varchar NOT NULL,
	index int NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (level_id) REFERENCES levels (id)
);
CREATE TABLE talents (
	id varchar(36) NOT NULL,
	level_id varchar(36) NOT NULL,
	reference_id varchar NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (level_id) REFERENCES levels (id)
);
CREATE TABLE skills (
	id varchar(36) NOT NULL,
	level_id varchar(36) NOT NULL,
	reference_id varchar NOT NULL,
	PRIMARY KEY (id),
	FOREIGN KEY (level_id) REFERENCES levels (id)
);
