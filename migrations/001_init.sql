BEGIN;

CREATE TABLE IF NOT EXISTS markets (
  id varchar(128) PRIMARY KEY,
  started bigint NOT NULL,
  finished bigint NOT NULL,
  up_token_id varchar(128) NOT NULL,
  down_token_id varchar(128) NOT NULL,
  resolved boolean NOT NULL,
  winner varchar(128)
);

CREATE TABLE IF NOT EXISTS market_prices (
  id bigserial PRIMARY KEY,
  market_id varchar(128) NOT NULL REFERENCES markets(id) ON DELETE CASCADE,
  query_time bigint NOT NULL,
  best_up_sell_price double precision NOT NULL,
  best_up_sell_size double precision NOT NULL,
  best_up_buy_price double precision NOT NULL,
  best_up_buy_size double precision NOT NULL,
  best_down_sell_price double precision NOT NULL,
  best_down_sell_size double precision NOT NULL,
  best_down_buy_price double precision NOT NULL,
  best_down_buy_size double precision NOT NULL
);

COMMIT;
