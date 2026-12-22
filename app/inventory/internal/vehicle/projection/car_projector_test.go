//go:build unit

package projection_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"vehicle-sharing-go/app/inventory/internal/vehicle/domain/event"
	"vehicle-sharing-go/app/inventory/internal/vehicle/projection"
	"vehicle-sharing-go/app/inventory/internal/vehicle/projection/mock"
)

type carProjectorUnitSuite struct {
	suite.Suite
	ctx           context.Context
	mockCtrl      *gomock.Controller
	vinDecoder    *mock.MockVINDecoder
	carRepo       *mock.MockCarRepository
	carProjection *projection.Car
	sut           *projection.CarProjector
}

func (s *carProjectorUnitSuite) SetupTest() {
	s.ctx = context.Background()

	s.mockCtrl = gomock.NewController(s.T())
	s.vinDecoder = mock.NewMockVINDecoder(s.mockCtrl)
	s.carRepo = mock.NewMockCarRepository(s.mockCtrl)

	s.carProjection = s.buildCarProjection(
		uuid.New(),
		time.Now(),
		time.Now().Add(time.Second),
		s.buildVinDataProjection(
			"4Y1SL65848Z411439",
			"country",
			"manufacturer",
			"brand",
			"2000",
			"Gasoline",
			"Jazz",
			"2023",
			"Barcelona",
			"411439",
		),
		"Spectral Blue",
	)

	s.sut = projection.NewCarProjector(s.vinDecoder, s.carRepo)
}

func (s *carProjectorUnitSuite) TearDownTest() {
	s.mockCtrl.Finish()
}

func TestVehicleUnitSuite(t *testing.T) {
	suite.Run(t, new(carProjectorUnitSuite))
}

func (s *carProjectorUnitSuite) TestProjectCarCreated() {
	s.vinDecoder.EXPECT().Decode(s.ctx, s.carProjection.VIN).Return(s.carProjection.VINData, nil)
	s.carRepo.EXPECT().Create(s.ctx, s.carProjection).Return(nil)

	s.Require().NoError(s.runSut())
}

func (s *carProjectorUnitSuite) TestProjectCarCreatedVINDecoderErr() {
	vinDecoderErr := errors.New("vin decoder error")
	s.vinDecoder.EXPECT().Decode(s.ctx, s.carProjection.VIN).Return(nil, vinDecoderErr)

	s.Require().EqualError(s.runSut(), vinDecoderErr.Error())
}

func (s *carProjectorUnitSuite) TestProjectCarCreatedCarRepoCreateErr() {
	s.vinDecoder.EXPECT().Decode(s.ctx, s.carProjection.VIN).Return(s.carProjection.VINData, nil)

	carRepoCreateErr := errors.New("car repo create error")
	s.carRepo.EXPECT().Create(s.ctx, gomock.Any()).Return(carRepoCreateErr)

	s.Require().EqualError(s.runSut(), carRepoCreateErr.Error())
}

func (s *carProjectorUnitSuite) TestCarJSONFieldNames() {
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	car := s.buildCarProjection(
		uuid.MustParse("b1e3580a-acd5-4081-9d2c-74366a580f36"),
		createdAt,
		createdAt.Add(time.Second),
		s.buildVinDataProjection(
			"4Y1SL65848Z411439",
			"country",
			"manufacturer",
			"brand",
			"2000",
			"Gasoline",
			"Jazz",
			"2023",
			"Barcelona",
			"411439",
		),
		"Spectral Blue",
	)

	actual, err := json.Marshal(car)

	s.Require().NoError(err)
	s.Require().JSONEq(`{
		"id": "b1e3580a-acd5-4081-9d2c-74366a580f36",
		"createdAt": "2026-01-02T03:04:05Z",
		"updatedAt": "2026-01-02T03:04:06Z",
		"vin": "4Y1SL65848Z411439",
		"country": "country",
		"manufacturer": "manufacturer",
		"brand": "brand",
		"engineSize": "2000",
		"fuelType": "Gasoline",
		"model": "Jazz",
		"year": "2023",
		"assemblyPlant": "Barcelona",
		"sn": "411439",
		"color": "Spectral Blue"
	}`, string(actual))
}

func (s *carProjectorUnitSuite) buildCarProjection(
	id uuid.UUID,
	createdAt,
	updatedAt time.Time,
	vinData *projection.VINData,
	color string,
) *projection.Car {
	return &projection.Car{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		VINData:   vinData,
		Color:     color,
	}
}

func (s *carProjectorUnitSuite) buildVinDataProjection(
	vinNumber,
	country,
	manufacturer,
	brand,
	engineSize,
	fuelType,
	model,
	year,
	assemblyPlant,
	sn string,
) *projection.VINData {
	return &projection.VINData{
		VIN:           vinNumber,
		Country:       &country,
		Manufacturer:  &manufacturer,
		Brand:         &brand,
		EngineSize:    &engineSize,
		FuelType:      &fuelType,
		Model:         &model,
		Year:          &year,
		AssemblyPlant: &assemblyPlant,
		SN:            &sn,
	}
}

func (s *carProjectorUnitSuite) runSut() error {
	payload := &event.CarCreatedPayload{
		VinNumber: s.carProjection.VIN,
		Color:     s.carProjection.Color,
		CreatedAt: s.carProjection.CreatedAt,
		UpdatedAt: s.carProjection.UpdatedAt,
	}

	return s.sut.ProjectCarCreated(s.ctx, s.carProjection.ID, payload)
}
