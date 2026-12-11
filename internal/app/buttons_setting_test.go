package app

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juancer/milo/internal/secrets"
	"github.com/juancer/milo/internal/store"
	"github.com/juancer/milo/internal/system"
)

func appWithButtons(t *testing.T, hardware, buttonsEnabled string) *App {
	t.Helper()
	return appWithSettings(t, hardware, map[string]string{"buttons.enabled": buttonsEnabled})
}

func appWithSettings(t *testing.T, hardware string, settings map[string]string) *App {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for k, v := range settings {
		if v == "" {
			continue
		}
		if err := st.SetSetting(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	vault, _ := secrets.New(make([]byte, 32), st)
	a, err := New(ctx, system.Config{Hardware: hardware, DataDir: t.TempDir()}, slog.New(slog.NewTextHandler(io.Discard, nil)), st, vault)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	return a
}

// A mini-PC has no Pi buttons: with them off Milo must not open a GPIO chip (which could
// claim chipset lines) and must not report the missing buttons as a hardware problem.
func TestButtonsOffOpensNoGPIOAndRecordsNoHardwareError(t *testing.T) {
	for _, hardware := range []string{"mock", ""} {
		a := appWithButtons(t, hardware, "0")
		if a.GPIO != nil || a.Buttons != nil {
			t.Errorf("hardware %q: GPIO=%v Buttons=%v, want neither", hardware, a.GPIO, a.Buttons)
		}
		for _, msg := range a.HardwareErrors {
			if strings.Contains(msg, "button") {
				t.Errorf("hardware %q: unexpected hardware error %q", hardware, msg)
			}
		}
	}
}

func TestButtonsAreOnByDefaultAndWhenEnabled(t *testing.T) {
	for _, setting := range []string{"", "1"} {
		a := appWithButtons(t, "mock", setting)
		if a.GPIO == nil || a.Buttons == nil {
			t.Errorf("setting %q: GPIO=%v Buttons=%v, want both", setting, a.GPIO, a.Buttons)
		}
	}
}

// gpio.chip names a chip that cannot exist on any machine, so whether /dev/gpiochip0 is present
// does not matter: an attempt to open it is visible as a hardware error, and none may be made
// while the buttons are off.
func TestButtonsOffNeverTriesToOpenTheConfiguredChip(t *testing.T) {
	const noSuchChip = "milo-test-no-such-chip"
	opened := func(a *App) bool {
		for _, msg := range a.HardwareErrors {
			if strings.Contains(msg, noSuchChip) {
				return true
			}
		}
		return false
	}
	if a := appWithSettings(t, "", map[string]string{"gpio.chip": noSuchChip, "buttons.enabled": "1"}); !opened(a) {
		t.Fatalf("control: with buttons on the chip should have been tried: %v", a.HardwareErrors)
	}
	if a := appWithSettings(t, "", map[string]string{"gpio.chip": noSuchChip, "buttons.enabled": "0"}); opened(a) {
		t.Fatalf("with buttons off the chip was tried: %v", a.HardwareErrors)
	}
}
