//go:build unit

package mysql_test

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-mysql-org/go-mysql/canal"
	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	binlogmysql "vehicle-sharing-go/pkg/message-relay/source/binlog/mysql"
	"vehicle-sharing-go/pkg/message-relay/source/binlog/mysql/mock"
)

// stubEventHandler is a minimal canal.EventHandler test double.
// DummyEventHandler provides no-op implementations of every interface method;
// we only override OnPosSynced so the position channel works as in production.
type stubEventHandler struct {
	canal.DummyEventHandler
	posCh chan mysql.Position
}

func newStubEventHandler() (*stubEventHandler, <-chan mysql.Position) {
	posCh := make(chan mysql.Position)
	return &stubEventHandler{posCh: posCh}, posCh
}

func (h *stubEventHandler) OnPosSynced(_ *replication.EventHeader, p mysql.Position, _ mysql.GTIDSet, _ bool) error {
	h.posCh <- p
	return nil
}

// --- suite ---

type mySQLSourceSuite struct {
	suite.Suite
	mockCtrl         *gomock.Controller
	mockCanal        *mock.MockCanal
	mockStateHandler *mock.MockStateHandler
	handler          *stubEventHandler
	posCh            <-chan mysql.Position
}

func TestMySQLSourceSuite(t *testing.T) {
	suite.Run(t, new(mySQLSourceSuite))
}

func (s *mySQLSourceSuite) SetupTest() {
	s.mockCtrl = gomock.NewController(s.T())
	s.mockCanal = mock.NewMockCanal(s.mockCtrl)
	s.mockStateHandler = mock.NewMockStateHandler(s.mockCtrl)
	s.handler, s.posCh = newStubEventHandler()
}

func (s *mySQLSourceSuite) TearDownTest() {
	s.mockCtrl.Finish()
}

// --- constructor ---

func (s *mySQLSourceSuite) TestNewSourceRegistersEventHandlerOnCanal() {
	s.mockCanal.EXPECT().SetEventHandler(s.handler)

	binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Second)
}

// --- Run: error paths ---

func (s *mySQLSourceSuite) TestRunReturnsGetLastPositionError() {
	s.mockCanal.EXPECT().SetEventHandler(s.handler)
	s.mockStateHandler.EXPECT().GetLastPosition(gomock.Any()).Return(mysql.Position{}, errors.New("redis unavailable"))

	sut := binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Hour)
	s.EqualError(sut.Run(), "redis unavailable")
}

func (s *mySQLSourceSuite) TestRunReturnsRunFromError() {
	s.mockCanal.EXPECT().SetEventHandler(s.handler)
	s.mockStateHandler.EXPECT().GetLastPosition(gomock.Any()).Return(mysql.Position{}, nil)
	s.mockCanal.EXPECT().RunFrom(mysql.Position{}).Return(errors.New("binlog stream broken"))
	s.mockCanal.EXPECT().Close()
	s.mockStateHandler.EXPECT().SetLastPosition(gomock.Any(), mysql.Position{}).Return(nil)

	sut := binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Hour)
	s.EqualError(sut.Run(), "binlog stream broken")
}

// --- Run: happy path ---

func (s *mySQLSourceSuite) TestRunCallsRunFromWithLastCheckpointedPosition() {
	lastPos := mysql.Position{Name: "binlog.000003", Pos: 1024}
	s.mockCanal.EXPECT().SetEventHandler(s.handler)
	s.mockStateHandler.EXPECT().GetLastPosition(gomock.Any()).Return(lastPos, nil)
	s.mockCanal.EXPECT().RunFrom(lastPos).Return(nil)
	s.mockCanal.EXPECT().Close()
	s.mockStateHandler.EXPECT().SetLastPosition(gomock.Any(), lastPos).Return(nil)

	sut := binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Hour)
	s.NoError(sut.Run())
}

// --- Close ---

func (s *mySQLSourceSuite) TestCloseCallsCanalClose() {
	s.mockCanal.EXPECT().SetEventHandler(s.handler)
	s.mockCanal.EXPECT().Close()

	sut := binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Second)
	sut.Close()
}

// --- position channel update ---

func (s *mySQLSourceSuite) TestRunUpdatesLastPositionFromPositionChan() {
	newPos := mysql.Position{Name: "binlog.000005", Pos: 4096}
	canClose := make(chan struct{})

	s.mockCanal.EXPECT().SetEventHandler(s.handler)
	s.mockStateHandler.EXPECT().GetLastPosition(gomock.Any()).Return(mysql.Position{}, nil)
	s.mockCanal.EXPECT().RunFrom(mysql.Position{}).DoAndReturn(func(mysql.Position) error {
		<-canClose
		return nil
	})
	s.mockCanal.EXPECT().Close()
	// The ctx.Done final checkpoint must use the updated position, not the initial empty one.
	s.mockStateHandler.EXPECT().SetLastPosition(gomock.Any(), newPos).Return(nil)

	sut := binlogmysql.NewSource(s.mockCanal, s.handler, s.posCh, s.mockStateHandler, time.Hour)

	done := make(chan error)
	go func() { done <- sut.Run() }()

	// OnPosSynced does a blocking channel send; it returns only after Actor 2 has read the
	// value, which guarantees lastPosition is updated before we trigger shutdown.
	posDelivered := make(chan struct{})
	go func() {
		_ = s.handler.OnPosSynced(nil, newPos, nil, false)
		close(posDelivered)
	}()
	<-posDelivered

	close(canClose) // shut down RunFrom; ctx.Done final checkpoint will use newPos
	s.NoError(<-done)
}

// --- ticker checkpoint error ---

// Runs in a synctest bubble: the ticker uses fake time, and if Run never returns (e.g. the
// error is ignored and the next tick hits an unexpected SetLastPosition call), the test
// fails at once with a deadlock instead of hanging. Every double the bubble blocks on is
// created inside it, so synctest sees the goroutines as durably blocked.
func (s *mySQLSourceSuite) TestRunReturnsCheckpointErrorOnTick() {
	synctest.Test(s.T(), func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockCanal := mock.NewMockCanal(ctrl)
		mockStateHandler := mock.NewMockStateHandler(ctrl)
		handler, posCh := newStubEventHandler()
		canClose := make(chan struct{})
		checkpointErr := errors.New("checkpoint failed")

		mockCanal.EXPECT().SetEventHandler(handler)
		mockStateHandler.EXPECT().GetLastPosition(gomock.Any()).Return(mysql.Position{}, nil)
		mockCanal.EXPECT().RunFrom(mysql.Position{}).DoAndReturn(func(mysql.Position) error {
			<-canClose
			return nil
		})
		// When Actor 2 returns an error, okrun calls canal.Close() as the Actor 1 interrupt.
		// That interrupt must unblock RunFrom so the goroutine can exit cleanly.
		mockCanal.EXPECT().Close().DoAndReturn(func() { close(canClose) })
		mockStateHandler.EXPECT().SetLastPosition(gomock.Any(), mysql.Position{}).Return(checkpointErr)

		sut := binlogmysql.NewSource(mockCanal, handler, posCh, mockStateHandler, time.Second)
		require.ErrorIs(t, sut.Run(), checkpointErr)
	})
}
