//go:build unit

package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/goa/rest"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/goa/rest/mock"
	"vehicle-sharing-go/pkg/domain"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	goahttp "goa.design/goa/v3/http"
	goa "goa.design/goa/v3/pkg"

	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/goa/gen/car"
	carsvr "vehicle-sharing-go/app/inventory/internal/vehicle/handler/goa/gen/http/car/server"
	"vehicle-sharing-go/app/inventory/internal/vehicle/projection"
)

type carUnitSuite struct {
	suite.Suite
	ctx                   context.Context
	mockCtrl              *gomock.Controller
	mockCreateCarCHandler *mock.MockCreateCarCommandHandler
	mockCarQueryService   *mock.MockFindCarQueryService
	sut                   *rest.CarHandler
}

func (s *carUnitSuite) SetupTest() {
	s.ctx = context.Background()

	s.mockCtrl = gomock.NewController(s.T())
	s.mockCarQueryService = mock.NewMockFindCarQueryService(s.mockCtrl)
	s.mockCreateCarCHandler = mock.NewMockCreateCarCommandHandler(s.mockCtrl)

	s.sut = rest.NewCarHandler(s.mockCreateCarCHandler, s.mockCarQueryService)
}

func (s *carUnitSuite) TearDownTest() {
	s.mockCtrl.Finish()
}

func TestCarUnitSuite(t *testing.T) {
	suite.Run(t, new(carUnitSuite))
}

func (s *carUnitSuite) TestGet() {
	tests := []struct {
		name               string
		carID              uuid.UUID
		carProjectionFound bool
		carCreatedAt       time.Time
		carUpdatedAt       time.Time
		vinNumber          string
		country            string
		manufacturer       string
		brand              string
		engineSize         string
		fuelType           string
		model              string
		year               string
		assemblyPlant      string
		sn                 string
		color              string
		querySvcErr        error
		sutErrMsg          string
		goaErrName         string
	}{
		{
			name:               "Return car resource with all optional data set",
			carID:              uuid.New(),
			carProjectionFound: true,
			carCreatedAt:       time.Now().Add(-time.Hour),
			carUpdatedAt:       time.Now(),
			vinNumber:          "4Y1SL65848Z411439",
			country:            "country",
			manufacturer:       "manufacturer",
			brand:              "brand",
			engineSize:         "2000",
			fuelType:           "Gasoline",
			model:              "Jazz",
			year:               "2023",
			assemblyPlant:      "Barcelona",
			sn:                 "411439",
			color:              "Spectral Blue",
		},
		{
			name:               "Return car resource with only mandatory data set",
			carID:              uuid.New(),
			carProjectionFound: true,
			carCreatedAt:       time.Now().Add(-time.Minute * 2),
			carUpdatedAt:       time.Now().Add(-time.Minute),
			vinNumber:          "4Z1SL65848Z411440",
			color:              "Black Bullet",
		},
		{
			name:        "Return internal goa.ServiceError when query service Find() return error",
			carID:       uuid.New(),
			querySvcErr: errors.New("query service Find() err"),
			sutErrMsg:   rest.ErrInternal.Error(),
			goaErrName:  "internal",
		},
		{
			name:       "Return notFound goa.ServiceError when query service Find() return nil projection",
			carID:      uuid.New(),
			sutErrMsg:  rest.ErrNotFound.Error(),
			goaErrName: "notFound",
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.SetupTest()
			defer s.TearDownTest()

			var carProjection *projection.Car

			if tt.carProjectionFound {
				carProjection = &projection.Car{
					ID:        tt.carID,
					CreatedAt: tt.carCreatedAt,
					UpdatedAt: tt.carUpdatedAt,
					VINData: &projection.VINData{
						VIN:           tt.vinNumber,
						Country:       &tt.country,
						Manufacturer:  &tt.manufacturer,
						Brand:         &tt.brand,
						EngineSize:    &tt.engineSize,
						FuelType:      &tt.fuelType,
						Model:         &tt.model,
						Year:          &tt.year,
						AssemblyPlant: &tt.assemblyPlant,
						SN:            &tt.sn,
					},
					Color: tt.color,
				}
			}
			s.mockCarQueryService.EXPECT().Find(s.ctx, tt.carID).Return(carProjection, tt.querySvcErr)

			carResource, err := s.sut.Get(s.ctx, &car.GetPayload{ID: tt.carID.String()})

			var expectedCarResource *car.CarResource

			if tt.sutErrMsg == "" {
				s.Require().NoError(err)
				expectedCarResource = &car.CarResource{
					ID:        tt.carID.String(),
					CreatedAt: carProjection.CreatedAt.Format(time.RFC3339),
					UpdatedAt: carProjection.UpdatedAt.Format(time.RFC3339),
					Color:     carProjection.Color,
					VinData: &car.VinData{
						Vin:           car.Vin(carProjection.VIN),
						Country:       &tt.country,
						Manufacturer:  &tt.manufacturer,
						Brand:         &tt.brand,
						EngineSize:    &tt.engineSize,
						FuelType:      &tt.fuelType,
						Model:         &tt.model,
						Year:          &tt.year,
						AssemblyPlant: &tt.assemblyPlant,
						SN:            &tt.sn,
					},
				}
				s.Require().Equal(expectedCarResource, carResource)

				return
			}
			sErr, ok := err.(*goa.ServiceError)
			s.Require().True(ok)
			s.Require().Equal(tt.goaErrName, sErr.Name)
			s.Require().EqualError(sErr, tt.sutErrMsg)
			s.Require().Nil(carResource)
		})
	}
}

func (s *carUnitSuite) TestGetOverHTTPResponseBody() {
	carID := uuid.MustParse("b1e3580a-acd5-4081-9d2c-74366a580f36")
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	country, manufacturer, brand := "country", "manufacturer", "brand"
	engineSize, fuelType, model := "2000", "Gasoline", "Jazz"
	year, assemblyPlant, sn := "2023", "Barcelona", "411439"
	s.mockCarQueryService.EXPECT().Find(gomock.Any(), carID).Return(&projection.Car{
		ID:        carID,
		CreatedAt: createdAt,
		UpdatedAt: createdAt.Add(time.Second),
		VINData: &projection.VINData{
			VIN:           "4Y1SL65848Z411439",
			Country:       &country,
			Manufacturer:  &manufacturer,
			Brand:         &brand,
			EngineSize:    &engineSize,
			FuelType:      &fuelType,
			Model:         &model,
			Year:          &year,
			AssemblyPlant: &assemblyPlant,
			SN:            &sn,
		},
		Color: "Spectral Blue",
	}, nil)

	rr := s.getOverHTTP(carID)

	s.Require().Equal(http.StatusOK, rr.Code, rr.Body.String())
	s.Require().JSONEq(`{
		"id": "b1e3580a-acd5-4081-9d2c-74366a580f36",
		"createdAt": "2026-01-02T03:04:05Z",
		"updatedAt": "2026-01-02T03:04:06Z",
		"color": "Spectral Blue",
		"vinData": {
			"vin": "4Y1SL65848Z411439",
			"country": "country",
			"manufacturer": "manufacturer",
			"brand": "brand",
			"engineSize": "2000",
			"fuelType": "Gasoline",
			"model": "Jazz",
			"year": "2023",
			"assemblyPlant": "Barcelona",
			"SN": "411439"
		}
	}`, rr.Body.String())
}

// getOverHTTP sends the request through the generated goa HTTP server, so the
// response is encoded and validated against the design like in production.
func (s *carUnitSuite) getOverHTTP(carID uuid.UUID) *httptest.ResponseRecorder {
	mux := goahttp.NewMuxer()
	carsvr.Mount(mux, carsvr.New(car.NewEndpoints(s.sut), mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, carsvr.GetCarPath(carID.String()), nil))

	return rr
}

func (s *carUnitSuite) TestCreate() {
	tests := []struct {
		name        string
		carID       uuid.UUID
		vinNumber   string
		color       string
		cHandlerErr error
		sutErr      error
		goaErrName  string
	}{
		{
			name:      "Created with no error",
			carID:     uuid.New(),
			vinNumber: "4Y1SL65848Z411439",
			color:     "Spectral Blue",
		},
		{
			name:        "Return conflict goa.ServiceError when command handler return domain conflict error",
			carID:       uuid.New(),
			vinNumber:   "4Z1SL65848Z411440",
			color:       "Black Bullet",
			cHandlerErr: domain.ErrConflict,
			sutErr:      domain.ErrConflict,
			goaErrName:  "conflict",
		},
		{
			name:        "Return internal goa.ServiceError when command handler return error",
			carID:       uuid.New(),
			vinNumber:   "4Z1SL65848Z411440",
			color:       "Black Bullet",
			cHandlerErr: errors.New("command handler err"),
			sutErr:      rest.ErrInternal,
			goaErrName:  "internal",
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.SetupTest()
			defer s.TearDownTest()

			cmd := &command.CreateCar{
				VIN:   tt.vinNumber,
				ID:    tt.carID,
				Color: tt.color,
			}
			s.mockCreateCarCHandler.EXPECT().Handle(s.ctx, cmd).Return(tt.cHandlerErr)

			payload := &car.CreatePayload{ID: tt.carID.String(), Vin: car.Vin(tt.vinNumber), Color: tt.color}
			err := s.sut.Create(s.ctx, payload)

			if tt.sutErr == nil {
				s.Require().NoError(err)
				return
			}
			var sErr *goa.ServiceError
			ok := errors.As(err, &sErr)
			s.Require().True(ok)
			s.Require().Equal(tt.goaErrName, sErr.Name)
			s.Require().EqualError(sErr, tt.sutErr.Error())
		})
	}
}
