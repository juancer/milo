# Business

## Product
- Milo: parent-controlled, screenless voice assistant and family messenger for a child's room, running on a Raspberry Pi (3B or newer). Positioned as an alternative to Alexa/Google/Siri for kids.
- Open source, noncommercial license (LICENSE, NOTICE). Contributions are PR-only (CONTRIBUTING.md).
- Nothing hardcoded to a family or service; all settings live in one SQLite file on the device.

## Users
- Child: talks to the device (wake word, buttons), hears messages, answers by button or voice.
- Parents/administrators: manage the device from a local web admin panel and from a Telegram administration menu.
- Relatives (e.g. grandparents): send text/voice messages through a Telegram bot; only approved contacts are accepted.
- Owner: first admin, created in the browser at first run.

## Features
- Wake word detected on device; local answers (time, date, weather, sums, timers, volume, "no escuches") without the LLM; open questions go to a chosen LLM (OpenAI-compatible: OpenRouter, Groq).
- Telegram inbox/outbox: new messages announced by voice, unheard ones offered after the next answer; child can send a message to a relative by voice (text or voice, record or dictate).
- Skills: timers, reminders, music (Spotify Connect speaker, Premium needed, plus local audio files), weather, calendar.
- Physical buttons (talk, volume, reply to contact, emergency), each configurable.
- Wi-Fi management, encrypted backups, audit log, emergency channel, alerts (warnings/errors) to Telegram chosen in the panel.

## Business rules visible in the code/docs
- The LLM is untrusted: it can only call a fixed list of validated actions through the Action Engine and never runs commands.
- Telegram users are untrusted until authorized/approved (invitations, approval requests).
- Usage schedules: features have allowed hours (timezone-aware); nothing is announced at night (e.g. 2 am).
- Blocked phrases and input/output moderation are parent-defined.
- Only the owner can download/restore backups, add/reset/remove admins, and choose the external wake-word helper; admins cannot remove themselves or the owner.
- Spotify catalog names are restricted for the assistant like the calendar (migration/PR #15).
- Interface, notification, assistant and voice languages are separate settings. UI languages: English and Spanish (es/en); English is the fallback. Voice commands work in Spanish and English.
- Admin UI is local-network only, plain HTTP; never expose to the Internet.
- Child cannot change parental configuration.

## UI language
- Admin panel and notifications: English and Spanish (catalogs in `web/admin/src/i18n/locales/{en,es}.json` and `internal/i18n/locales/<code>/messages.json`).
- Every user-facing string is a translation key.
