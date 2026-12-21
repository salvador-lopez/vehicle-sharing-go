//go:build integration

package bootstrap_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/bootstrap"
	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm/model"
	modelpkg "vehicle-sharing-go/pkg/database/gorm/model"
	"vehicle-sharing-go/pkg/database/test/integration/gorm"
)

const (
	vin                 = "4Y1SL65848Z411439"
	byAggregateIDClause = "aggregate_id = ?"
)

type bootstrapIntegrationSuite struct {
	gorm.DatabaseSuite
	carID uuid.UUID
}

func TestBootstrapIntegrationSuite(t *testing.T) {
	suite.Run(t, new(bootstrapIntegrationSuite))
}

func (s *bootstrapIntegrationSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	s.carID = uuid.New()
}

func (s *bootstrapIntegrationSuite) TearDownTest() {
	s.Conn().Db().Delete(&model.Car{}, s.carID)
	s.Conn().Db().Where(byAggregateIDClause, s.carID).Delete(&modelpkg.OutboxRecord{})
	s.DatabaseSuite.TearDownTest()
}

func (s *bootstrapIntegrationSuite) TestNewWiresCreateCarHandler() {
	deps, err := s.newDependencies()
	s.Require().NoError(err)

	err = deps.CreateCarHandler.Handle(s.Ctx(), &command.CreateCar{ID: s.carID, VIN: vin, Color: "red"})
	s.Require().NoError(err)

	var car model.Car
	s.Require().NoError(s.Conn().Db().First(&car, s.carID).Error)
	var outboxRecord modelpkg.OutboxRecord
	s.Require().NoError(s.Conn().Db().Where(byAggregateIDClause, s.carID).First(&outboxRecord).Error)
}

func (s *bootstrapIntegrationSuite) TestNewFailsWhenDatabaseIsUnreachable() {
	dsn := s.DSNConfig()
	dsn.Password = "wrong-password"

	_, err := bootstrap.New(bootstrap.Config{DSN: dsn})

	s.Require().ErrorContains(err, "creating db connection")
}

func (s *bootstrapIntegrationSuite) TestNewMigratesTables() {
	migrator := s.Conn().Db().Migrator()
	s.Require().NoError(migrator.DropTable(&model.Car{}, &modelpkg.OutboxRecord{}))

	_, err := s.newDependencies()
	s.Require().NoError(err)

	s.Require().True(migrator.HasTable(&model.Car{}))
	s.Require().True(migrator.HasTable(&modelpkg.OutboxRecord{}))
}

func (s *bootstrapIntegrationSuite) TestNewFailsWhenMigrationFails() {
	db := s.Conn().Db()
	s.Require().NoError(db.Migrator().DropTable(&model.Car{}))
	s.T().Cleanup(func() { s.Require().NoError(db.Migrator().DropTable(&model.Car{})) })
	// Duplicated VINs make adding the unique VIN index fail.
	s.Require().NoError(db.Exec("CREATE TABLE cars (id varchar(36) PRIMARY KEY, vin_number varchar(17))").Error)
	s.Require().NoError(db.Exec("INSERT INTO cars (id, vin_number) VALUES (?, ?), (?, ?)", uuid.New(), vin, uuid.New(), vin).Error)

	_, err := s.newDependencies()

	s.Require().ErrorContains(err, "auto-migrating models")
}

func (s *bootstrapIntegrationSuite) newDependencies() (*bootstrap.Dependencies, error) {
	return bootstrap.New(bootstrap.Config{DSN: s.DSNConfig()})
}
