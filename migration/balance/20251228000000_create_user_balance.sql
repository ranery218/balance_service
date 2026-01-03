-- +goose Up

CREATE TABLE user_balance (
	user_id VARCHAR(255) NOT NULL,
	balance DECIMAL(10, 2) NOT NULL,
	PRIMARY KEY (user_id)
);

-- +goose Down

DROP TABLE IF EXISTS user_balance;