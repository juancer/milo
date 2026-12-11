package web

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func storedButtonsSetting(t *testing.T, e *env) string {
	t.Helper()
	v, err := e.store.GetSetting(context.Background(), "buttons.enabled")
	if err != nil {
		return ""
	}
	return v
}

func putSystemWith(t *testing.T, e *env, mutate func(*systemDTO)) string {
	t.Helper()
	cookie := e.login(t)
	sys := decode[systemDTO](t, e.do(t, "GET", "/api/system", "", cookie, nil))
	mutate(&sys)
	body, _ := json.Marshal(sys)
	return string(body)
}

func TestPhysicalButtonsSettingIsOnByDefaultAndAuditedWhenChanged(t *testing.T) {
	e := newEnv(t, true)
	cookie := e.login(t)
	sys := decode[systemDTO](t, e.do(t, "GET", "/api/system", "", cookie, nil))
	if sys.ButtonsEnabled == nil || !*sys.ButtonsEnabled {
		t.Fatal("physical buttons must be on by default so existing Pi installs keep working")
	}

	off := false
	sys.ButtonsEnabled = &off
	body, _ := json.Marshal(sys)
	if resp := e.do(t, "PUT", "/api/system", string(body), cookie, nil); resp.StatusCode != 200 {
		t.Fatalf("turning buttons off = %d", resp.StatusCode)
	}
	if got := storedButtonsSetting(t, e); got != "0" {
		t.Fatalf("stored setting = %q, want 0", got)
	}
	if again := decode[systemDTO](t, e.do(t, "GET", "/api/system", "", cookie, nil)); again.ButtonsEnabled == nil || *again.ButtonsEnabled {
		t.Fatal("GET still reports the buttons as on")
	}

	entries, _ := e.store.ListAudit(context.Background(), 10)
	audited := 0
	for _, en := range entries {
		if en.Action == "settings.buttons" {
			audited += en.Repeats
			if !strings.Contains(en.Details, "false") || en.Actor != "admin" {
				t.Errorf("audit entry = %+v", en)
			}
		}
	}
	if audited != 1 {
		t.Fatalf("settings.buttons audit entries = %d, want 1", audited)
	}

	// Saving the same value again is not a change.
	e.do(t, "PUT", "/api/system", string(body), cookie, nil)
	entries, _ = e.store.ListAudit(context.Background(), 20)
	audited = 0
	for _, en := range entries {
		if en.Action == "settings.buttons" {
			audited += en.Repeats
		}
	}
	if audited != 1 {
		t.Fatalf("an unchanged value was audited again: %d entries", audited)
	}
}

func TestPhysicalButtonsSettingRejectsAnyoneWhoIsNotASignedInAdministrator(t *testing.T) {
	e := newEnv(t, true)
	body := putSystemWith(t, e, func(s *systemDTO) { off := false; s.ButtonsEnabled = &off })

	// No session.
	if resp := e.do(t, "PUT", "/api/system", body, nil, nil); resp.StatusCode != 401 {
		t.Errorf("without a session = %d, want 401", resp.StatusCode)
	}
	// A session that was signed out.
	cookie := e.login(t)
	e.do(t, "POST", "/api/logout", "", cookie, nil)
	if resp := e.do(t, "PUT", "/api/system", body, cookie, nil); resp.StatusCode != 401 {
		t.Errorf("after logout = %d, want 401", resp.StatusCode)
	}
	// An administrator who has not yet replaced the generated password.
	owner := e.login(t)
	created := decode[map[string]any](t, e.post(t, "/api/admins", map[string]string{"username": "mom"}, owner))
	mom := e.loginAs(t, "mom", created["generated_password"].(string))
	if resp := e.do(t, "PUT", "/api/system", body, mom, nil); resp.StatusCode != 403 {
		t.Errorf("before changing the generated password = %d, want 403", resp.StatusCode)
	}

	if got := storedButtonsSetting(t, e); got != "" {
		t.Fatalf("a rejected request changed the setting to %q", got)
	}
}

func TestPhysicalButtonsSettingRejectsMissingOrForeignCSRFProof(t *testing.T) {
	e := newEnv(t, true)
	body := putSystemWith(t, e, func(s *systemDTO) { off := false; s.ButtonsEnabled = &off })
	cookie := e.login(t)

	for name, headers := range map[string]map[string]string{
		"missing client header": {clientHeader: ""},
		"wrong client header":   {clientHeader: "0"},
		"cross-origin":          {"Origin": "http://evil.example"},
	} {
		if resp := e.do(t, "PUT", "/api/system", body, cookie, headers); resp.StatusCode != 403 {
			t.Errorf("%s = %d, want 403", name, resp.StatusCode)
		}
	}
	if got := storedButtonsSetting(t, e); got != "" {
		t.Fatalf("a rejected request changed the setting to %q", got)
	}
}

func TestPhysicalButtonsSettingRejectsANonBooleanValue(t *testing.T) {
	e := newEnv(t, true)
	cookie := e.login(t)
	body := putSystemWith(t, e, func(*systemDTO) {})
	body = strings.Replace(body, `"buttons_enabled":true`, `"buttons_enabled":"off"`, 1)
	if resp := e.do(t, "PUT", "/api/system", body, cookie, nil); resp.StatusCode != 400 {
		t.Fatalf("non-boolean = %d, want 400", resp.StatusCode)
	}
	if got := storedButtonsSetting(t, e); got != "" {
		t.Fatalf("setting = %q", got)
	}
}

// A panel still cached from before this setting existed sends no buttons_enabled: that must
// never turn the buttons off (or back on).
func TestSavingSystemSettingsWithoutTheButtonsFieldKeepsTheCurrentValue(t *testing.T) {
	for _, start := range []string{"1", "0"} {
		e := newEnv(t, true)
		cookie := e.login(t)
		if err := e.store.SetSetting(context.Background(), "buttons.enabled", start); err != nil {
			t.Fatal(err)
		}
		sys := decode[systemDTO](t, e.do(t, "GET", "/api/system", "", cookie, nil))
		sys.DeviceName = "Renamed"
		raw, _ := json.Marshal(sys)
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		delete(fields, "buttons_enabled")
		body, _ := json.Marshal(fields)
		if resp := e.do(t, "PUT", "/api/system", string(body), cookie, nil); resp.StatusCode != 200 {
			t.Fatalf("start %q: PUT without the field = %d", start, resp.StatusCode)
		}
		if got := storedButtonsSetting(t, e); got != start {
			t.Errorf("start %q: stored setting became %q", start, got)
		}
		entries, _ := e.store.ListAudit(context.Background(), 20)
		for _, en := range entries {
			if en.Action == "settings.buttons" {
				t.Errorf("start %q: an omitted field was audited as a change", start)
			}
		}
	}
}
