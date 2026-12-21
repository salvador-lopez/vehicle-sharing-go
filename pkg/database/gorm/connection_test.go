//go:build unit

package gorm_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"testing"
	"testing/synctest"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"
	"gorm.io/gorm/logger"

	databasegorm "vehicle-sharing-go/pkg/database/gorm"
)

type failingDBConnector struct {
	gormdb.ConnPool
	err error
}

type captureDBPlugin struct {
	db *gormdb.DB
}

func (p *captureDBPlugin) Name() string {
	return "capture_db"
}

func (p *captureDBPlugin) Initialize(db *gormdb.DB) error {
	p.db = db
	return nil
}

type mockSQLPoolPlugin struct {
	pool *sql.DB
}

func (p mockSQLPoolPlugin) Name() string {
	return "mock_sql_pool"
}

func (p mockSQLPoolPlugin) Initialize(db *gormdb.DB) error {
	originalPool, err := db.DB()
	if err != nil {
		return err
	}
	if err := originalPool.Close(); err != nil {
		return err
	}
	db.ConnPool = p.pool
	db.Statement.ConnPool = p.pool
	return nil
}

func setupMockSQLPool(t *testing.T, config *gormdb.Config, expectedCloses int) {
	t.Helper()

	pool, mock, err := sqlmock.New()
	require.NoError(t, err)
	for i := 0; i < expectedCloses; i++ {
		mock.ExpectClose()
	}
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})
	plugin := mockSQLPoolPlugin{pool: pool}
	config.Plugins = map[string]gormdb.Plugin{plugin.Name(): plugin}
}

func (c failingDBConnector) GetDBConn() (*sql.DB, error) {
	return nil, c.err
}

type failingDBConnectorPlugin struct {
	t   *testing.T
	err error
}

func (p failingDBConnectorPlugin) Name() string {
	return "failing_db_connector"
}

func (p failingDBConnectorPlugin) Initialize(db *gormdb.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	p.t.Cleanup(func() {
		require.NoError(p.t, sqlDB.Close())
	})
	db.Statement.ConnPool = failingDBConnector{ConnPool: db.Statement.ConnPool, err: p.err}
	return nil
}

func newConstructorTestConnection(t *testing.T, config *databasegorm.Config, dsnConfig databasegorm.DSNConfig, gormConfig *gormdb.Config) (*databasegorm.Connection, error) {
	t.Helper()

	connection, err := databasegorm.NewConnectionFromConfig(
		config,
		dsnConfig,
		gormConfig,
	)
	if err != nil {
		return connection, err
	}
	require.NotNil(t, connection)
	require.NotNil(t, connection.Db())

	sqlDB, err := connection.Db().DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, sqlDB.Close())
	})

	return connection, nil
}

func TestNewConnectionFromConfig(t *testing.T) {
	const maxOpenConnections = 5
	const connectionLifetime = time.Millisecond
	const query = "SELECT 1"
	dbConnectionErr := errors.New("failed to retrieve SQL connection")
	dsnConfig := newTestDSNConfig()
	invalidDSNConfig := dsnConfig
	invalidDSNConfig.DatabaseName = "gorm?timeout=invalid&"

	tests := []struct {
		name                 string
		config               databasegorm.Config
		dsnConfig            databasegorm.DSNConfig
		prepareStatements    bool
		maxOpenConnections   int
		expectedErrorMessage string
		expectedError        error
		setup                func(*testing.T, *gormdb.Config)
		verify               func(*testing.T, *sql.DB)
		fakeTime             bool
	}{
		{
			name: "sets maximum open connections",
			config: databasegorm.Config{
				MaxOpenConns:              maxOpenConnections,
				SkipInitializeWithVersion: true,
			},
			maxOpenConnections: maxOpenConnections,
			dsnConfig:          dsnConfig,
		},
		{
			name: "sets maximum idle connections",
			config: databasegorm.Config{
				MaxIdleConns:              1,
				SkipInitializeWithVersion: true,
			},
			dsnConfig: dsnConfig,
			setup: func(t *testing.T, config *gormdb.Config) {
				setupMockSQLPool(t, config, 2)
			},
			verify: func(t *testing.T, pool *sql.DB) {
				first, err := pool.Conn(context.Background())
				require.NoError(t, err)
				second, err := pool.Conn(context.Background())
				require.NoError(t, err)
				require.NoError(t, first.Close())
				require.NoError(t, second.Close())

				require.Equal(t, 1, pool.Stats().Idle)
			},
		},
		{
			name:     "sets maximum connection lifetime",
			fakeTime: true,
			config: databasegorm.Config{
				MaxIdleConns:              1,
				ConnMaxLifetime:           connectionLifetime,
				SkipInitializeWithVersion: true,
			},
			dsnConfig: dsnConfig,
			setup: func(t *testing.T, config *gormdb.Config) {
				setupMockSQLPool(t, config, 1)
			},
			verify: func(t *testing.T, pool *sql.DB) {
				conn, err := pool.Conn(context.Background())
				require.NoError(t, err)
				time.Sleep(2 * connectionLifetime)
				require.NoError(t, conn.Close())

				stats := pool.Stats()
				require.EqualValues(t, 1, stats.MaxLifetimeClosed)
				require.Zero(t, stats.Idle)
			},
		},
		{
			name: "allows unlimited open connections for a negative limit",
			config: databasegorm.Config{
				MaxOpenConns:              -1,
				SkipInitializeWithVersion: true,
			},
			maxOpenConnections: 0,
			dsnConfig:          dsnConfig,
		},
		{
			name: "enables query logging",
			config: databasegorm.Config{
				LogQueries:                true,
				SkipInitializeWithVersion: true,
			},
			dsnConfig: dsnConfig,
		},
		{
			name: "preserves prepared statement configuration",
			config: databasegorm.Config{
				SkipInitializeWithVersion: true,
			},
			dsnConfig:         dsnConfig,
			prepareStatements: true,
		},
		{
			name: "returns SQL connection retrieval error",
			config: databasegorm.Config{
				SkipInitializeWithVersion: true,
			},
			dsnConfig:     dsnConfig,
			expectedError: dbConnectionErr,
			setup: func(t *testing.T, config *gormdb.Config) {
				plugin := failingDBConnectorPlugin{t: t, err: dbConnectionErr}
				config.Plugins = map[string]gormdb.Plugin{plugin.Name(): plugin}
			},
		},
		{
			name: "returns GORM opening error for invalid DSN",
			config: databasegorm.Config{
				SkipInitializeWithVersion: true,
			},
			dsnConfig:            invalidDSNConfig,
			expectedErrorMessage: `time: invalid duration "invalid"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			test := func(t *testing.T) {
				var output bytes.Buffer
				gormConfig := &gormdb.Config{
					DryRun:               true,
					DisableAutomaticPing: true,
					PrepareStmt:          tt.prepareStatements,
					Logger: logger.New(log.New(&output, "", 0), logger.Config{
						LogLevel: logger.Silent,
					}),
				}
				if tt.setup != nil {
					tt.setup(t, gormConfig)
				}
				connection, err := newConstructorTestConnection(t, &tt.config, tt.dsnConfig, gormConfig)
				if tt.expectedError != nil {
					require.ErrorIs(t, err, tt.expectedError)
					require.Nil(t, connection)
					return
				}
				if tt.expectedErrorMessage != "" {
					require.ErrorContains(t, err, tt.expectedErrorMessage)
					require.Nil(t, connection)
					return
				}
				require.NoError(t, err)
				require.Equal(t, tt.prepareStatements, connection.Db().PrepareStmt)
				sqlDB, err := connection.Db().DB()
				require.NoError(t, err)
				require.Equal(t, tt.maxOpenConnections, sqlDB.Stats().MaxOpenConnections)

				if tt.verify != nil {
					tt.verify(t, sqlDB)
				}

				require.NoError(t, connection.Db().WithContext(context.Background()).Exec(query).Error)
				if tt.config.LogQueries {
					require.Contains(t, output.String(), query)
				} else {
					require.Empty(t, output.String())
				}
			}
			if tt.fakeTime {
				// gorm leaks goroutines (e.g. the prepared statement LRU cleaner) that synctest rejects,
				// so only cases that need fake time run inside a bubble.
				synctest.Test(t, test)
				return
			}
			test(t)
		})
	}
}

func TestConnectionDbReturnsBaseDB(t *testing.T) {
	capture := &captureDBPlugin{}
	connection, err := newConstructorTestConnection(t,
		&databasegorm.Config{SkipInitializeWithVersion: true},
		newTestDSNConfig(),
		&gormdb.Config{
			DisableAutomaticPing: true,
			Plugins:              map[string]gormdb.Plugin{capture.Name(): capture},
		},
	)
	require.NoError(t, err)

	require.NotNil(t, capture.db)
	require.Same(t, capture.db, connection.Db())
}

func newTransactionTestConnection(t *testing.T) (*databasegorm.Connection, sqlmock.Sqlmock) {
	t.Helper()

	pool, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	plugin := mockSQLPoolPlugin{pool: pool}
	connection, err := newConstructorTestConnection(t,
		&databasegorm.Config{
			MaxIdleConns:              1,
			SkipInitializeWithVersion: true,
		},
		newTestDSNConfig(),
		&gormdb.Config{
			DisableAutomaticPing: true,
			Plugins:              map[string]gormdb.Plugin{plugin.Name(): plugin},
		},
	)
	require.NoError(t, err)
	return connection, mock
}

func TestConnectionDbReturnsActiveTransaction(t *testing.T) {
	connection, mock := newTransactionTestConnection(t)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectClose()
	baseDB := connection.Db()

	err := connection.Transaction(context.Background(), func(_ context.Context) error {
		transactionDB := connection.Db()
		require.NotSame(t, baseDB, transactionDB)
		require.IsType(t, &sql.Tx{}, transactionDB.Statement.ConnPool)
		require.Same(t, transactionDB, connection.Db())
		return nil
	})

	require.NoError(t, err)
	require.Same(t, baseDB, connection.Db())
}

func TestConnectionTransactionRollsBackOnCallbackError(t *testing.T) {
	connection, mock := newTransactionTestConnection(t)
	mock.ExpectBegin()
	mock.ExpectRollback()
	mock.ExpectClose()
	baseDB := connection.Db()
	callbackErr := errors.New("transaction callback failed")

	err := connection.Transaction(context.Background(), func(_ context.Context) error {
		require.NotSame(t, baseDB, connection.Db())
		return callbackErr
	})

	require.ErrorIs(t, err, callbackErr)
	require.Same(t, baseDB, connection.Db())
}

func TestConnectionIsDuplicateEntryErr(t *testing.T) {
	connection := &databasegorm.Connection{}
	tests := []struct {
		name        string
		err         error
		isDuplicate bool
	}{
		{
			name: "true",
			err: &mysql.MySQLError{
				Number:  1062,
				Message: "Duplicate entry",
			},
			isDuplicate: true,
		},
		{
			name:        "false",
			err:         errors.New("database error"),
			isDuplicate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.isDuplicate, connection.IsDuplicateEntryErr(tt.err))
		})
	}
}
