package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yo61/go-udap/v3/cli/output"
	"github.com/yo61/go-udap/v3/udap"
)

func renderTo(t *testing.T, f output.Format, r output.Result) string {
	t.Helper()
	var buf bytes.Buffer
	if err := output.Render(&buf, f, r); err != nil {
		t.Fatalf("Render(%s): %v", f, err)
	}
	return buf.String()
}

func TestSortedParamsTextSortsByKey(t *testing.T) {
	got := renderTo(t, output.Text, sortedParams(map[string]string{
		"hostname":    "foo",
		"lan_ip_mode": "1",
		"interface":   "0",
	}))
	if want := "hostname=foo\ninterface=0\nlan_ip_mode=1\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParamListJSONKeepsOrderAndEscapes(t *testing.T) {
	list := paramList{{"wireless_SSID", `say "hi" <&>`}, {"hostname", ""}}
	got := renderTo(t, output.JSON, list)
	want := `{"wireless_SSID":"say \"hi\" \u003c\u0026\u003e","hostname":""}` + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParamListJSONEmptyIsEmptyObject(t *testing.T) {
	for name, list := range map[string]paramList{"nil": nil, "empty": sortedParams(nil)} {
		if got := renderTo(t, output.JSON, list); got != "{}\n" {
			t.Errorf("%s: got %q, want %q", name, got, "{}\n")
		}
	}
}

func TestGetResultTextIsBareForOneParam(t *testing.T) {
	got := renderTo(t, output.Text, getResult{paramList{{"lan_ip_mode", "1"}}})
	if got != "1\n" {
		t.Errorf("got %q, want %q", got, "1\n")
	}
}

func TestGetResultTextKeepsRequestOrder(t *testing.T) {
	got := renderTo(t, output.Text, getResult{paramList{{"lan_ip_mode", "1"}, {"hostname", "foo"}}})
	if want := "lan_ip_mode=1\nhostname=foo\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFormatDeviceInfoLines(t *testing.T) {
	var buf bytes.Buffer
	d := &udap.Device{
		MAC:      udap.MustParseMAC("aa:bb:cc:dd:ee:ff"),
		Name:     "Receiver",
		Model:    "Squeezebox Receiver",
		Firmware: "77",
		IP:       "192.168.1.50",
		State:    "wait_slimserver",
	}
	formatDeviceInfo(&buf, d)
	got := buf.String()
	for _, want := range []string{
		"aa:bb:cc:dd:ee:ff", "Receiver", "Squeezebox Receiver",
		"77", "192.168.1.50", "wait_slimserver",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("info output missing %q; got %q", want, got)
		}
	}
}

func TestFormatDeviceInfoOmitsEmptyFields(t *testing.T) {
	var buf bytes.Buffer
	d := &udap.Device{MAC: udap.MustParseMAC("aa:bb:cc:dd:ee:ff"), IP: "0.0.0.0"}
	formatDeviceInfo(&buf, d)
	got := buf.String()
	for _, unexpected := range []string{"Name:", "Model:", "Firmware:", "State:", "HW Rev:", "UUID:"} {
		if strings.Contains(got, unexpected) {
			t.Errorf("output should omit %q for empty value; got %q", unexpected, got)
		}
	}
}

func TestFormatDeviceInfoIncludesHardwareRevAndUUID(t *testing.T) {
	mac, err := udap.ParseMAC("00:04:20:00:00:01")
	if err != nil {
		t.Fatalf("ParseMAC: %v", err)
	}
	d := &udap.Device{
		MAC:         mac,
		IP:          "192.168.1.50",
		Name:        "test",
		HardwareRev: "0005",
		UUID:        "000102030405060708090a0b0c0d0e0f",
	}
	var buf bytes.Buffer
	formatDeviceInfo(&buf, d)
	out := buf.String()
	for _, want := range []string{"0005", "000102030405060708090a0b0c0d0e0f", "HW Rev", "UUID"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q; got:\n%s", want, out)
		}
	}
}
