package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/juancer/milo/internal/app"
	"github.com/juancer/milo/internal/audio"
	"github.com/juancer/milo/internal/telegram"
)

func (s *server) systemRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/system", s.requireAuth(s.getSystem))
	mux.Handle("PUT /api/system", s.requireAuth(s.putSystem))
	mux.Handle("POST /api/system/restart", s.requireAuth(s.restart))
	mux.Handle("GET /api/logs", s.requireAuth(s.logs))
}

type systemDTO struct {
	DeviceName     string   `json:"device_name"`
	Timezone       string   `json:"timezone"`
	RetentionDays  int      `json:"message_retention_days"`
	AnnounceSender bool     `json:"announce_sender"`
	LongPressMS    int      `json:"long_press_ms"`
	DoublePressMS  int      `json:"double_press_ms"`
	ButtonsEnabled *bool    `json:"buttons_enabled"` // nil on PUT: keep the current value
	Audio          audioDTO `json:"audio"`
}

type audioDTO struct {
	CaptureDevice  string `json:"capture_device"`
	PlaybackDevice string `json:"playback_device"`
	MixerCard      string `json:"mixer_card"`
	MixerControl   string `json:"mixer_control"`
}

func (s *server) getSystem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	name, _ := s.app.Store.DeviceName(ctx)
	buttonsOn := s.app.Setting(ctx, app.SettingButtonsEnabled, "1") != "0"
	writeJSON(w, http.StatusOK, systemDTO{
		DeviceName:     name,
		Timezone:       s.app.Schedules.Location(ctx).String(),
		RetentionDays:  s.app.IntSetting(ctx, "messages.retention_days", 30),
		AnnounceSender: s.app.Setting(ctx, telegram.SettingAnnounceName, "0") == "1",
		LongPressMS:    s.app.IntSetting(ctx, "buttons.long_press_ms", 800),
		DoublePressMS:  s.app.IntSetting(ctx, "buttons.double_press_ms", 350),
		ButtonsEnabled: &buttonsOn,
		Audio: audioDTO{
			CaptureDevice:  s.app.Setting(ctx, "audio.capture_device", audio.DefaultALSAConfig.CaptureDevice),
			PlaybackDevice: s.app.Setting(ctx, "audio.playback_device", audio.DefaultALSAConfig.PlaybackDevice),
			MixerCard:      s.app.Setting(ctx, "audio.mixer_card", audio.DefaultALSAConfig.MixerCard),
			MixerControl:   s.app.Setting(ctx, "audio.mixer_control", audio.DefaultALSAConfig.MixerControl),
		},
	})
}

func (s *server) putSystem(w http.ResponseWriter, r *http.Request) {
	var d systemDTO
	if !decodeJSON(w, r, &d) {
		return
	}
	d.DeviceName = strings.TrimSpace(d.DeviceName)
	cfg := audio.ALSAConfig{CaptureDevice: d.Audio.CaptureDevice, PlaybackDevice: d.Audio.PlaybackDevice,
		MixerCard: d.Audio.MixerCard, MixerControl: d.Audio.MixerControl}
	switch {
	case d.DeviceName == "" || len([]rune(d.DeviceName)) > 40:
		writeError(w, http.StatusBadRequest, "web.err.the_device_name_must_be_1_40_characters")
	case d.RetentionDays < 0 || d.RetentionDays > 365:
		writeError(w, http.StatusBadRequest, "web.err.message_retention_must_be_0_keep_to_365_days")
	case d.LongPressMS < 300 || d.LongPressMS > 3000 || d.DoublePressMS < 150 || d.DoublePressMS > 1000:
		writeError(w, http.StatusBadRequest, "web.err.long_press_must_be_300_3000_ms_and_double_pr")
	case cfg.Validate() != nil:
		writeError(w, http.StatusBadRequest, cfg.Validate().Error())
	default:
		ctx := r.Context()
		set := func(k, v string) {
			if err := s.app.Store.SetSetting(ctx, k, v); err != nil {
				s.app.Log.Error("save setting", "key", k, "error", err)
			}
		}
		s.app.Store.SetDeviceName(ctx, d.DeviceName) //nolint:errcheck
		set("messages.retention_days", strconv.Itoa(d.RetentionDays))
		set(telegram.SettingAnnounceName, map[bool]string{true: "1", false: "0"}[d.AnnounceSender])
		set("buttons.long_press_ms", strconv.Itoa(d.LongPressMS))
		set("buttons.double_press_ms", strconv.Itoa(d.DoublePressMS))
		if d.ButtonsEnabled != nil {
			wasOn := s.app.Setting(ctx, app.SettingButtonsEnabled, "1") != "0"
			set(app.SettingButtonsEnabled, map[bool]string{true: "1", false: "0"}[*d.ButtonsEnabled])
			if wasOn != *d.ButtonsEnabled {
				s.audit(r, "settings.buttons", "", map[string]string{"enabled": strconv.FormatBool(*d.ButtonsEnabled)})
			}
		}
		set("audio.capture_device", cfg.CaptureDevice)
		set("audio.playback_device", cfg.PlaybackDevice)
		set("audio.mixer_card", cfg.MixerCard)
		set("audio.mixer_control", cfg.MixerControl)
		s.audit(r, "settings.system", "", nil)
		s.getSystem(w, r)
	}
}

func (s *server) restart(w http.ResponseWriter, r *http.Request) {
	s.audit(r, "system.restart", "", nil)
	if !s.app.Restart() {
		writeError(w, http.StatusNotImplemented, "web.err.restart_is_not_available_in_this_mode")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]bool{"restarting": true})
}

func (s *server) logs(w http.ResponseWriter, _ *http.Request) {
	lines := []string{}
	if s.app.Logs != nil {
		lines = s.app.Logs.Lines()
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": lines})
}
