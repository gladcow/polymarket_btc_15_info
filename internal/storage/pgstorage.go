package storage

import (
	"context"
	"database/sql"
	"fmt"
	"polymarket_btc_15_info/internal/logger"
	"polymarket_btc_15_info/internal/models"
	"strconv"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type DBTX interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}

type PgStorage struct {
	db   *sql.DB
	exec DBTX
	tx   *sql.Tx
}

func NewPgStorage(dsn string) (*PgStorage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Log.Error("Failed to open database", zap.Error(err))
		return nil, err
	}
	err = initDB(db)
	if err != nil {
		logger.Log.Error("Failed to init database", zap.Error(err))
		return nil, err
	}
	return &PgStorage{
		db:   db,
		exec: db,
	}, nil
}

func initDB(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		logger.Log.Error("Failed to create exec transaction", zap.Error(err))
		return err
	}
	defer func() {
		err = tx.Rollback()
		if err != nil {
			logger.Log.Info("Failed to rollback exec transaction", zap.String("error", err.Error()))
		}
	}()

	_, err = tx.Exec("CREATE TABLE IF NOT EXISTS markets (" +
		"id varchar(64) PRIMARY KEY, " +
		"started bigint NOT NULL, " +
		"finished bigint NOT NULL, " +
		"up_token_id varchar(64) NOT NULL, " +
		"down_token_id varchar(64) NOT NULL, " +
		"resolved boolean NOT NULL, " +
		"winner varchar(64))")
	if err != nil {
		logger.Log.Error("Failed to create exec table", zap.Error(err))
		return err
	}
	_, err = tx.Exec("CREATE TABLE IF NOT EXISTS market_prices (" +
		"id bigserial PRIMARY KEY, " +
		"market_id varchar(64) NOT NULL REFERENCES markets(id) ON DELETE CASCADE, " +
		"query_time bigint NOT NULL, " +
		"best_up_sell_price double precision NOT NULL, " +
		"best_up_sell_size double precision NOT NULL, " +
		"best_up_buy_price double precision NOT NULL, " +
		"best_up_buy_size double precision NOT NULL, " +
		"best_down_sell_price double precision NOT NULL, " +
		"best_down_sell_size double precision NOT NULL, " +
		"best_down_buy_price double precision NOT NULL, " +
		"best_down_buy_size double precision NOT NULL)")
	if err != nil {
		logger.Log.Error("Failed to create exec table", zap.Error(err))
		return err
	}
	return tx.Commit()
}

func (s *PgStorage) BeginTx() error {
	if s.tx != nil {
		logger.Log.Error("attempt to create embedded transaction")
		return fmt.Errorf("attempt to create embedded transaction")
	}
	tx, err := s.db.Begin()
	if err != nil {
		logger.Log.Error("Failed to create exec transaction", zap.Error(err))
		return err
	}
	s.exec = tx
	s.tx = tx
	return nil
}

func (s *PgStorage) CommitTx() error {
	if s.tx == nil {
		logger.Log.Error("attempt to commit closed transaction")
		return fmt.Errorf("attempt to commit closed transaction")
	}
	err := s.tx.Commit()
	if err != nil {
		logger.Log.Error("Failed to commit exec transaction", zap.Error(err))
		return err
	}
	s.exec = s.db
	s.tx = nil
	return nil
}

func (s *PgStorage) RollbackTx() error {
	if s.tx == nil {
		logger.Log.Error("attempt to rollback closed transaction")
		return fmt.Errorf("attempt to rollback closed transaction")
	}
	err := s.tx.Rollback()
	if err != nil {
		logger.Log.Error("Failed to rollback exec transaction", zap.Error(err))
		return err
	}
	s.exec = s.db
	s.tx = nil
	return nil
}

func (s *PgStorage) Close() error {
	return s.db.Close()
}

func (s *PgStorage) CreateMarket(ctx context.Context, info models.MarketInfo) error {
	_, err := s.exec.ExecContext(
		ctx,
		"INSERT INTO markets (id, started, finished, up_token_id, down_token_id, resolved, winner) "+
			"VALUES ($1, $2, $3, $4, $5, $6, $7)",
		info.Id,
		info.Started,
		info.Finished,
		info.UpTokenId,
		info.DownTokenId,
		info.Resolved,
		info.Winner,
	)
	return err
}

func (s *PgStorage) GetMarket(ctx context.Context, id string) (models.MarketInfo, error) {
	row := s.exec.QueryRowContext(
		ctx,
		"SELECT id, started, finished, up_token_id, down_token_id, resolved, winner "+
			"FROM markets WHERE id = $1",
		id,
	)
	return scanMarketInfo(row)
}

func (s *PgStorage) GetMarketByTime(ctx context.Context, marketTime time.Time) (models.MarketInfo, error) {
	row := s.exec.QueryRowContext(
		ctx,
		"SELECT id, started, finished, up_token_id, down_token_id, resolved, winner "+
			"FROM markets WHERE $1 BETWEEN started AND finished ORDER BY started DESC LIMIT 1",
		models.FixedTime(marketTime.UTC()),
	)
	return scanMarketInfo(row)
}

func (s *PgStorage) UpdateMarket(ctx context.Context, info models.MarketInfo) error {
	result, err := s.exec.ExecContext(
		ctx,
		"UPDATE markets SET started = $2, finished = $3, up_token_id = $4, down_token_id = $5, resolved = $6, winner = $7 "+
			"WHERE id = $1",
		info.Id,
		info.Started,
		info.Finished,
		info.UpTokenId,
		info.DownTokenId,
		info.Resolved,
		info.Winner,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *PgStorage) DeleteMarket(ctx context.Context, id string) error {
	result, err := s.exec.ExecContext(ctx, "DELETE FROM markets WHERE id = $1", id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *PgStorage) AddMarketPrices(ctx context.Context, prices models.MarketPrices) error {
	_, err := s.exec.ExecContext(
		ctx,
		"INSERT INTO market_prices (market_id, query_time, best_up_sell_price, best_up_sell_size, "+
			"best_up_buy_price, best_up_buy_size, best_down_sell_price, best_down_sell_size, "+
			"best_down_buy_price, best_down_buy_size) "+
			"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)",
		prices.MarketId,
		prices.QueryTime,
		prices.BestUpSellPrice,
		prices.BestUpSellSize,
		prices.BestUpBuyPrice,
		prices.BestUpBuySize,
		prices.BestDownSellPrice,
		prices.BestDownSellSize,
		prices.BestDownBuyPrice,
		prices.BestDownBuySize,
	)
	return err
}

func (s *PgStorage) GetMarketPrices(ctx context.Context, marketId string, pageOffset uint64, pageLen uint64) ([]models.MarketPrices, error) {
	if pageLen == 0 {
		return []models.MarketPrices{}, nil
	}
	rows, err := s.exec.QueryContext(
		ctx,
		"SELECT id, market_id, query_time, best_up_sell_price, best_up_sell_size, "+
			"best_up_buy_price, best_up_buy_size, best_down_sell_price, best_down_sell_size, "+
			"best_down_buy_price, best_down_buy_size "+
			"FROM market_prices WHERE market_id = $1 ORDER BY id LIMIT $2 OFFSET $3",
		marketId,
		pageLen,
		pageOffset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prices := make([]models.MarketPrices, 0)
	for rows.Next() {
		var item models.MarketPrices
		err = rows.Scan(
			&item.Id,
			&item.MarketId,
			&item.QueryTime,
			&item.BestUpSellPrice,
			&item.BestUpSellSize,
			&item.BestUpBuyPrice,
			&item.BestUpBuySize,
			&item.BestDownSellPrice,
			&item.BestDownSellSize,
			&item.BestDownBuyPrice,
			&item.BestDownBuySize,
		)
		if err != nil {
			return nil, err
		}
		prices = append(prices, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return prices, nil
}

func (s *PgStorage) DeleteMarketPrices(ctx context.Context, marketId uint64) error {
	_, err := s.exec.ExecContext(
		ctx,
		"DELETE FROM market_prices WHERE market_id = $1",
		strconv.FormatUint(marketId, 10),
	)
	return err
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanMarketInfo(row rowScanner) (models.MarketInfo, error) {
	var info models.MarketInfo
	var winner sql.NullString
	err := row.Scan(
		&info.Id,
		&info.Started,
		&info.Finished,
		&info.UpTokenId,
		&info.DownTokenId,
		&info.Resolved,
		&winner,
	)
	if err != nil {
		return models.MarketInfo{}, err
	}
	if winner.Valid {
		info.Winner = winner.String
	}
	return info, nil
}
