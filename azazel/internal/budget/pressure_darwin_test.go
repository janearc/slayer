package budget

import (
	"encoding/binary"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"golang.org/x/sys/unix"
)

// pressureHost is the generated adapter mock reading a healthy host whose
// memory pressure level is level.
func pressureHost(t *testing.T, level uint32) *MockadmissionHostAdapter {
	t.Helper()
	host := NewMockadmissionHostAdapter(gomock.NewController(t))
	host.EXPECT().Now().Return(time.Now()).AnyTimes()
	host.EXPECT().Statfs(gomock.Any()).DoAndReturn(func(int) (unix.Statfs_t, error) { return queueDisk() }).AnyTimes()
	host.EXPECT().SysctlRaw(gomock.Any()).DoAndReturn(func(key string) ([]byte, error) {
		data := sampleRaw(key)
		if key == "kern.memorystatus_vm_pressure_level" {
			binary.NativeEndian.PutUint32(data, level)
		}
		return data, nil
	}).AnyTimes()
	return host
}

// At warning the queue holds new starts and stops nothing: not ready, no
// stop, and the cause says memory.
func TestWarningPressureHoldsAndDoesNotStop(t *testing.T) {
	got, err := observeQueueHost(t.Context(), t.TempDir(), pressureHost(t, pressureWarning))
	if err != nil || got.Ready || got.Stop || got.Cause != MemoryPressureStop || got.Pressure != "warning" {
		t.Fatal(got, err)
	}
}

// At critical the queue may stop running work, and says it is memory.
func TestCriticalPressureStops(t *testing.T) {
	got, err := observeQueueHost(t.Context(), t.TempDir(), pressureHost(t, pressureCritical))
	if err != nil || got.Ready || !got.Stop || got.Cause != MemoryPressureStop || got.Pressure != "critical" {
		t.Fatal(got, err)
	}
}

// Anti-test: at normal the same mock reads ready, with no cause and no stop.
func TestNormalPressureIsReady(t *testing.T) {
	got, err := observeQueueHost(t.Context(), t.TempDir(), pressureHost(t, pressureNormal))
	if err != nil || !got.Ready || got.Stop || got.Cause != "" || got.Pressure != "normal" {
		t.Fatal(got, err)
	}
}
