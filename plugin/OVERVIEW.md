# Paseo Pets

Shows the state of your Paseo agents on a native Windows desktop pet. The pet changes its animation when an agent is working, waiting for your confirmation, done or failed, and opens a small extra pet for each agent.

## How it works

Each running provider subagent gets its own small pet. While they run, the parent pet only appears if it needs your confirmation. Completed pets stay for 10 seconds and failed pets for 30 seconds.

The plugin follows agent events on the Paseo daemon and posts a short summary to the pet at `http://127.0.0.1:47321`. If the pet is not running, the plugin does nothing and agents run as usual. Background agents are ignored.

## Setup

- Windows 10 or 11 and Paseo 0.20.3 or later.
- The pet is a separate program, `pets.exe`, and is not part of this plugin. Build it from the `pet/` folder of the [repository](https://github.com/kaze-as/paseo-pets) with Go 1.27.4 or later; the [README](https://github.com/kaze-as/paseo-pets#readme) lists the steps.
- Set the `PETS_EXE` environment variable on the daemon host to the full path of `pets.exe`. Without it, the plugin looks for `pet\pets.exe` beside each plugin path listed in Paseo's `config.json`.
- Optional: set `PETS_URL` if the pet listens on another address.

## Capabilities

- **Launch pet** in the sidebar footer and the command palette starts `pets.exe` on the daemon host. A pet that is already running is not started again, and the pet keeps running when the plugin stops.
- When several agents are active, the main pet shows the most urgent state: waiting, then working, then the latest done or failed.
- Quota: the pet can show provider usage in a speech bubble and play animations as usage grows.

## Data access

The plugin sends data only to the pet on the local machine:

- The overall state and each foreground agent's state, keyed by agent ID. Agent titles, prompts and output are not sent.
- Provider usage read from Paseo at most every 5 minutes and after each turn: provider name, plan, used percentage and reset time.

To find `pets.exe`, the plugin reads the plugin paths in Paseo's `config.json`; it reads nothing else from it.

The pet has optional features of its own that contact other services: chat through the Claude Code CLI or an OpenAI-compatible API, Microsoft Edge text-to-speech, and weather through ipwho.is and Open-Meteo. The README explains what each one sends and how to turn it off.

## Limitations

- Windows only.
- Only events after the plugin starts are tracked. Agents that were already running when the plugin reloaded appear after their next turn.
- The plugin's labels follow Paseo's language: English, Simplified Chinese or Traditional Chinese. The pet program's own menus and settings are in Traditional Chinese.
