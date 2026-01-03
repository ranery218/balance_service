-- +goose Up

CREATE TABLE service_entry (
	user_id VARCHAR(255) NOT NULL,
	service_id VARCHAR(255) NOT NULL,
	order_id VARCHAR(255) NOT NULL,
	cost DECIMAL(10, 2) NOT NULL,
	PRIMARY KEY (user_id, service_id, order_id)
);

-- +goose Down

DROP TABLE IF EXISTS service_entry;
