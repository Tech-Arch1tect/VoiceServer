# VoiceServer

VoiceServer is a result of playing with the Home Assistant Voice Preview. I wasn't a massive fan of Home Assistant's voice assistant and wanted to write my own. 

I'm not a huge Home Assistant user, but I am extremely grateful for their commitment in the open source ecosystem. It's great to see an open source piece of hardware like this.

If it wasn't clear enough this is NOT a Home Assistant service. It just uses their Voice Preview hardware.

## What does it do

- allows configuration of Home Asssitant voice preview devices
- per-device configurations for STT, TTS, VAD and LLM usage
- STT, TTS, LLM all use OpenAI compatible services (either local or remote - managed externally). For example, you could use OpenAI's api for these services or host an OpenAI compatible API for each service locally.
- Configurable system prompts per-device.

## Configuration

Edit `.env` to configure database, mail, and other services.

## Getting started

1. Copy `.env.example` to `.env`
2. Run `go run main.go`
3. Visit http://localhost:8080

## Register your first device

TODO - proper instructions. Below are high level steps.

- Visit https://www.improv-wifi.com/ and configure wifi on your Voice Preview using either BLE or Serial.
- Launch a temporary instance of ESPHome Dashboard.
- Adopt your HA Voice Preview device in ESPHome Dashboard (copying the encryption key).
- Using the encrpytion key, add the device to VoiceServer via the web ui.
- You can now stop your tempoary ESPHome Dashboard instance. It is only needed for initial on-boarding.