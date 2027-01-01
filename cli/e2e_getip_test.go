package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/yo61/go-udap/v3/mocksbr"
	"github.com/yo61/go-udap/v3/udap"
)

func TestE2EGetIPHappyPath(t *testing.T) {
	network := mocksbr.NewNetwork(0, udap.NewNoOpLogger())
	t.Cleanup(func() { _ = network.Close() })
	if _, err := network.Add(mocksbr.DeviceConfig{
		MAC:        "00:04:20:00:00:01",
		IP:         "192.168.1.50",
		SubnetMask: "255.255.255.0",
		Gateway:    "192.168.1.1",
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	prev := newClient
	newClient = func(_ bool, _ io.Writer) (*udap.Client, error) {
		return udap.NewClientWithTransport(
			mocksbr.NewMockTransport(network),
			udap.NewNoOpLogger(),
		), nil
	}
	t.Cleanup(func() { newClient = prev })

	t.Cleanup(resetFlagsForTesting)
	var outBuf, errBuf bytes.Buffer
	err := Execute([]string{"getip", "00:04:20:00:00:01", "--timeout", "500ms"}, &outBuf, &errBuf)
	if err != nil {
		t.Fatalf("Execute returned %v; stderr=%s", err, errBuf.String())
	}
	for _, want := range []string{"192.168.1.50", "255.255.255.0", "192.168.1.1"} {
		if !strings.Contains(outBuf.String(), want) {
			t.Errorf("stdout missing %q; got:\n%s", want, outBuf.String())
		}
	}
}

func TestE2EGetIPMissingMACIsExitCodeOne(t *testing.T) {
	network := mocksbr.NewNetwork(1, udap.NewNoOpLogger())
	t.Cleanup(func() { _ = network.Close() })
	prev := newClient
	newClient = func(_ bool, _ io.Writer) (*udap.Client, error) {
		return udap.NewClientWithTransport(
			mocksbr.NewMockTransport(network),
			udap.NewNoOpLogger(),
		), nil
	}
	t.Cleanup(func() { newClient = prev })

	t.Cleanup(resetFlagsForTesting)
	var outBuf, errBuf bytes.Buffer
	err := Execute([]string{"getip", "aa:bb:cc:dd:ee:ff", "--timeout", "200ms"}, &outBuf, &errBuf)
	if ExitCode(err) != 1 {
		t.Errorf("exit code %d, want 1 (device not found)", ExitCode(err))
	}
}

func TestE2EGetIPTimeoutWhenDeviceDropsRequest(t *testing.T) {
	network := mocksbr.NewNetwork(0, udap.NewNoOpLogger())
	t.Cleanup(func() { _ = network.Close() })
	if _, err := network.Add(mocksbr.DeviceConfig{
		MAC:       "00:04:20:00:00:01",
		DropGetIP: true,
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	prev := newClient
	newClient = func(_ bool, _ io.Writer) (*udap.Client, error) {
		return udap.NewClientWithTransport(
			mocksbr.NewMockTransport(network),
			udap.NewNoOpLogger(),
		), nil
	}
	t.Cleanup(func() { newClient = prev })

	t.Cleanup(resetFlagsForTesting)
	var outBuf, errBuf bytes.Buffer
	err := Execute([]string{"getip", "00:04:20:00:00:01", "--timeout", "200ms"}, &outBuf, &errBuf)
	if ExitCode(err) != 1 {
		t.Errorf("exit code %d, want 1 (timeout)", ExitCode(err))
	}
}

func TestE2EGetIPMethodErrorPropagatesMessage(t *testing.T) {
	network := mocksbr.NewNetwork(0, udap.NewNoOpLogger())
	t.Cleanup(func() { _ = network.Close() })
	if _, err := network.Add(mocksbr.DeviceConfig{
		MAC:    "00:04:20:00:00:01",
		FailOn: []mocksbr.Op{mocksbr.OpGetIP},
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	prev := newClient
	newClient = func(_ bool, _ io.Writer) (*udap.Client, error) {
		return udap.NewClientWithTransport(
			mocksbr.NewMockTransport(network),
			udap.NewNoOpLogger(),
		), nil
	}
	t.Cleanup(func() { newClient = prev })

	t.Cleanup(resetFlagsForTesting)
	var outBuf, errBuf bytes.Buffer
	err := Execute([]string{"getip", "00:04:20:00:00:01", "--timeout", "500ms"}, &outBuf, &errBuf)
	if ExitCode(err) != 1 {
		t.Errorf("exit code %d, want 1 (device error reply)", ExitCode(err))
	}
	if err == nil || !strings.Contains(err.Error(), "mocksbr: configured to fail getip") {
		t.Errorf("error %v does not contain mocksbr's failure message", err)
	}
}
