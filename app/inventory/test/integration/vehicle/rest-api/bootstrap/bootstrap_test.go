//go:build integration

package bootstrap_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/bootstrap"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm/model"
	modelpkg "vehicle-sharing-go/pkg/database/gorm/model"
	"vehicle-sharing-go/pkg/database/test/integration/gorm"
)

const vin = "4Y1SL65848Z411439"

type bootstrapIntegrationSuite struct {
	gorm.DatabaseSuite
}

func TestBootstrapIntegrationSuite(t *testing.T) {
	suite.Run(t, new(bootstrapIntegrationSuite))
}

func (s *bootstrapIntegrationSuite) TestNew() {
	migrator := s.Conn().Db().Migrator()
	s.Require().NoError(migrator.DropTable(&model.Car{}, &modelpkg.OutboxRecord{}))

	deps, err := bootstrap.New(s.config())

	s.Require().NoError(err)
	s.Require().NotNil(deps.CreateCarHandler)
	s.Require().NotNil(deps.CarQueryService)
	s.Require().True(migrator.HasTable(&model.Car{}))
	s.Require().True(migrator.HasTable(&modelpkg.OutboxRecord{}))
}

func (s *bootstrapIntegrationSuite) TestNewFails() {
	wrongPassword := func() bootstrap.Config {
		config := s.config()
		config.DSN.Password = "wrong-password"
		return config
	}
	carsWithDuplicatedVINs := func() bootstrap.Config {
		db := s.Conn().Db()
		s.Require().NoError(db.Migrator().DropTable(&model.Car{}))
		s.T().Cleanup(func() { s.Require().NoError(db.Migrator().DropTable(&model.Car{})) })
		// Duplicated VINs make adding the unique VIN index fail.
		s.Require().NoError(db.Exec("CREATE TABLE cars (id varchar(36) PRIMARY KEY, vin_number varchar(17))").Error)
		s.Require().NoError(db.Exec("INSERT INTO cars (id, vin_number) VALUES (?, ?), (?, ?)", uuid.New(), vin, uuid.New(), vin).Error)
		return s.config()
	}
	tests := []struct {
		name    string
		arrange func() bootstrap.Config
		wantErr string
	}{
		{
			name:    "database unreachable",
			arrange: wrongPassword,
			wantErr: "creating db connection",
		},
		{
			name:    "migration fails",
			arrange: carsWithDuplicatedVINs,
			wantErr: "auto-migrating models",
		},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			_, err := bootstrap.New(tt.arrange())

			s.Require().ErrorContains(err, tt.wantErr)
		})
	}
}

func (s *bootstrapIntegrationSuite) config() bootstrap.Config {
	return bootstrap.Config{DSN: s.DSNConfig()}
}
