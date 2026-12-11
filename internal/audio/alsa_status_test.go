package audio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const miniPCCards = "**** List of PLAYBACK Hardware Devices ****\n" +
	"card 0: PCH [HDA Intel PCH], device 0: ALC892 Analog [ALC892 Analog]\n" +
	"card 1: Speaker [USB Speaker], device 0: USB Audio [USB Audio]\n"

// fakeAlsaTools puts stand-ins for the alsa-utils binaries first in PATH; aplay -l prints cards,
// but only in the C locale (like the real tool, it prints translated text otherwise). The test
// runs under a Spanish locale, so the parsing must not depend on it.
func fakeAlsaTools(t *testing.T, cards string) {
	t.Helper()
	dir := t.TempDir()
	list := filepath.Join(dir, "cards.txt")
	if err := os.WriteFile(list, []byte(cards), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LC_ALL", "es_ES.UTF-8")
	aplay := `if [ "$LC_ALL" = C ]; then cat ` + list + `; else echo 'tarjeta 0: PCH [HDA Intel PCH]'; fi`
	for name, body := range map[string]string{"aplay": aplay, "arecord": "exit 0", "amixer": "exit 0"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func statusFor(t *testing.T, playback string) Status {
	t.Helper()
	cfg := DefaultALSAConfig
	cfg.PlaybackDevice = playback
	a, err := NewALSA(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return a.Status(context.Background())
}

func TestStatusForAMissingCardNamesItAndPointsToTheSystemPage(t *testing.T) {
	fakeAlsaTools(t, miniPCCards)
	for _, device := range []string{"plughw:usbheadset", "hw:CARD=usbheadset,DEV=0", "hw:DEV=0,CARD=usbheadset", "hw:7"} {
		st := statusFor(t, device)
		card := "usbheadset"
		if device == "hw:7" {
			card = "7"
		}
		if st.Available || !strings.Contains(st.Detail, card) || !strings.Contains(st.Detail, "System") {
			t.Errorf("%s: %+v", device, st)
		}
		if strings.Contains(st.Detail, "WM8960") || strings.Contains(st.Detail, "overlay") {
			t.Errorf("%s: a non-WM8960 card must not get the overlay hint: %q", device, st.Detail)
		}
	}
}

func TestStatusForTheMissingDefaultCardKeepsTheOverlayHint(t *testing.T) {
	fakeAlsaTools(t, miniPCCards)
	st := statusFor(t, DefaultALSAConfig.PlaybackDevice)
	if st.Available || !strings.Contains(st.Detail, "device tree overlay") {
		t.Fatalf("default card missing: %+v", st)
	}
}

func TestStatusIsAvailableWhenTheConfiguredCardExists(t *testing.T) {
	fakeAlsaTools(t, miniPCCards)
	for _, device := range []string{"plughw:Speaker", "hw:CARD=PCH,DEV=0", "hw:DEV=0,CARD=PCH", "hw:1", "plughw:0,0", "default", "pulse"} {
		if st := statusFor(t, device); !st.Available {
			t.Errorf("%s: %+v", device, st)
		}
	}
}
