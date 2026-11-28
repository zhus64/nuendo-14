<h1 align="center">Nuendo 14 - Post-Production DAW on Windows 10/11</h1>

<p align="center"><i>Nuendo 14 is Steinberg's flagship audio workstation for film, television, and game post-production on Windows 10/11. This page documents the build's feature set, system requirements, configuration paths, engine options, shortcuts, and command-line interface for editors, re-recording mixers, and dialogue supervisors.</i></p>

<p align="center"><img src="https://img.shields.io/badge/Status-Working-3fb950?style=flat&labelColor=161b22" alt="Status Working">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-3178c6?style=flat&logo=windows&logoColor=white&labelColor=161b22" alt="Windows 10 | 11">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Type-Reference-7e57c2?style=flat&labelColor=161b22" alt="Type Reference">&nbsp;&nbsp;<img src="https://img.shields.io/badge/License-MIT-2ea44f?style=flat&labelColor=161b22" alt="License MIT">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Release-v1.0-2563eb?style=flat&labelColor=161b22" alt="Release v1.0"></p>

<p align="center"><img src="./assets/cover.png" alt="Nuendo 14 on Windows, reference page banner" width="100%"></p>

<p align="center">
  <a href="https://zhus64.github.io/nuendo-14/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./assets/Click-dark.svg">
      <img src="./assets/Click-light.svg" alt="Open reference page" width="300">
    </picture>
  </a>
</p>

<p align="center"><a href="#overview">Overview</a> &nbsp;|&nbsp; <a href="#requirements">Requirements</a> &nbsp;|&nbsp; <a href="#key-features">Key Features</a> &nbsp;|&nbsp; <a href="#configuration">Configuration</a> &nbsp;|&nbsp; <a href="#engine-comparison">Engine Comparison</a> &nbsp;|&nbsp; <a href="#keyboard-shortcuts">Keyboard Shortcuts</a> &nbsp;|&nbsp; <a href="#command-line-options">Command-Line Options</a> &nbsp;|&nbsp; <a href="#troubleshooting">Troubleshooting</a> &nbsp;|&nbsp; <a href="#faq">FAQ</a> &nbsp;|&nbsp; <a href="#notes">Notes</a></p>

## Overview

Nuendo 14 is a full-scale digital audio workstation built around picture-synchronized editing, immersive mixing, and dialogue restoration. The build targets long-form post workflows rather than music production, though both share the same Cubase-derived engine underneath.

### What It Does

The application records, edits, and mixes multitrack audio against locked picture references, with native support for Dolby Atmos, Auro-3D, and surround beds up to 9.1.6. Dialog cleanup, ADR, field recorder matching, and sound design tools are integrated modules rather than plugins.

### Who It Is For

Re-recording mixers, dialogue editors, sound designers, ADR supervisors, and game audio integrators working on Windows workstations. It assumes a calibrated monitoring chain, picture reference, and at least one control surface or Nuage-class console in production rooms.

### What Ships in the Build

The installer bundles the Nuendo application, the Nuendo remote helper (NRC), the Steinberg Library Manager, VST Transit bridge, and a minimal set of stock plugins. Third-party VST3 hosts and control-surface drivers are installed separately.

## Requirements

| Spec | Minimum | Recommended |
|---|---|---|
| OS | Windows 10 22H2 (64-bit) | Windows 11 23H2 (64-bit) |
| CPU | Intel Core i5 quad-core 2.5 GHz, AVX2 | Intel Core i9 or AMD Ryzen 9, 8+ cores, 4.0 GHz |
| RAM | 16 GB | 64 GB or more for Atmos sessions |
| GPU / Display | DirectX 11 GPU, 1920x1080 | Discrete GPU, dual 2560x1440 or 4K displays |
| Storage | 50 GB free for install, SSD | NVMe system drive plus dedicated NVMe media drive |
| Audio interface | ASIO 2.0 driver, 48 kHz capable | Multi-channel AD/DA, Word Clock, MADI or Dante |

## Key Features

* **Picture Lock Sync** , resolves frame-accurate timecode from LTC, VITC, MTC, and Madi embed against a loaded video reference.
* **Immersive Mixing** , routes beds and objects to Dolby Atmos 9.1.6, Auro-3D 13.1, and legacy 5.1/7.1 in a single session.
* **Dialogue Cleanup Suite** , applies spectral repair, de-noise, de-hum, and de-click across selected clips without leaving the edit window.
* **ADR Manager** , queues lines to talent, captures takes against cue markers, and auto-conforms them to picture changes.
* **Field Recorder Matching** , imports multichannel field recorder metadata and replaces camera audio with the corresponding source WAVs.
* **Sound Design Toolset** , includes frequency-domain pitch shifting, Render-in-Place with tails, and sampler-track triggering from picture markers.
* **Game Audio Connect** , exchanges assets and metadata with Wwise and FMOD through a local bridge without an intermediate export step.

## Configuration

| Path | Purpose |
|---|---|
| `%APPDATA%\Steinberg\Nuendo 14_64` | User preferences, key commands, window layouts, and recent project list |
| `%APPDATA%\Steinberg\Nuendo 14_64\Presets` | Channel strip, FX chain, and project template presets |
| `%LOCALAPPDATA%\Steinberg\Nuendo 14\Cache` | VST plugin scan cache and mediabay index database |
| `%LOCALAPPDATA%\Steinberg\CrashDumps` | Crash minidumps generated by the Nuendo watchdog |
| `%PROGRAMDATA%\Steinberg\Nuendo 14` | Machine-wide plugin paths, shared VST3 roots, and license shim settings |
| `%USERPROFILE%\Documents\Nuendo Projects` | Default project save location, unless overridden per-session |

| Setting | Default | Notes |
|---|---|---|
| Frame rate | 25 fps | Set per project under Project Setup; change before recording timecode |
| Auto-save interval | 15 min | Adjust under Preferences > General; auto-saves land in the project's edit folder |
| ASIO buffer | 512 samples | Raise to 1024 for Atmos mix sessions to reduce dropouts |
| Update channel | Stable | Switch to Beta under Steinberg Download Assistant for early builds |
| Plugin scan on launch | Enabled | Disable to speed startup once all VST3 hosts are registered |
| Telemetry | Disabled | Opt-in usage statistics, no project content transmitted |
| Log level | Warn | Verbose logging enabled via `NRC_LOG_LEVEL=debug` for support cases |

## Engine Comparison

| Audio engine | Latency (buffer 256) | CPU load (48-track Atmos bed) | Best for |
|---|---|---|---|
| ASIO (native) | 5.3 ms | 18% | Single-workstation editing and mixing |
| ASIO (via Dante Virtual Soundcard) | 8.0 ms | 19% | Networked rooms with shared I/O |
| WASAPI Exclusive | 10.7 ms | 22% | Systems without a dedicated audio interface |
| DirectSound | 42.0 ms | 24% | Legacy hardware only, not for monitoring critical sessions |

## Keyboard Shortcuts

| Action | Shortcut |
|---|---|
| Split at cursor | Alt+X |
| Glue selected events | Alt+G |
| Open Render-in-Place dialog | Ctrl+Shift+R |
| Toggle immersive (Atmos) monitoring | Ctrl+Alt+M |
| Insert marker at playhead | Shift+Insert |
| Go to next marker | Shift+B |
| Go to previous marker | Shift+N |
| Toggle snap to frame boundaries | Shift+J |
| Open ADR Manager | Ctrl+Alt+A |
| Re-conform field recorder audio | Ctrl+Shift+F |

## Command-Line Options

| Flag | Argument | Purpose |
|---|---|---|
| `-project` | `<path>` | Open the specified `.npr` project file on launch |
| `-importvideo` | `<path>` | Load a video file as the reference clip before session init |
| `-tc` | `<HH:MM:SS:FF>` | Set the playhead position and initial timecode |
| `-framerate` | `<23.976\|24\|25\|29.97\|30>` | Override the project frame rate at open |
| `-nosplash` | none | Skip the startup splash screen |
| `-safe` | none | Boot with third-party VST hosts disabled |
| `-remote` | `<port>` | Enable the Nuendo Remote Control server on the given TCP port |
| `-log` | `<level>` | Set log verbosity (`error`, `warn`, `info`, `debug`) |

```
Nuendo14.exe -project "D:\Post\S01E04\mix.npr" -importvideo "D:\Post\S01E04\ref.mxf" -tc 01:00:00:00 -framerate 24
```

| Exit Code | Meaning |
|---|---|
| 0 | Clean shutdown |
| 1 | Invalid command-line argument |
| 2 | Project file failed to load |
| 3 | Audio engine failed to initialize (no ASIO device) |
| 4 | License verification failed |

## Troubleshooting

### Session hangs at "Loading Video Engine"

Observed when the reference MXF uses a codec not registered with the MediaBay indexer, or when the GPU driver is stale.

1. Confirm the MXF codec is on Steinberg's supported list, or transcode to ProRes 422 HQ.
2. Delete `%LOCALAPPDATA%\Steinberg\Nuendo 14\Cache\mediabay.db` to force a reindex.
3. Update the GPU driver to the current stable release; avoid beta drivers.
4. Launch with `-safe` to confirm a third-party VST host is not blocking init.

### ASIO drops out during Atmos playback

Usually caused by buffer underruns on the monitoring interface when the object count exceeds CPU headroom.

1. Raise the ASIO buffer to 1024 samples in Studio Setup.
2. Disable unused input buses in the Atmos renderer's I/O tab.
3. Move the media drive off the same controller as the audio interface if shared.
4. Reduce the object renderer's real-time count from 118 to 64 for draft passes.

### Timecode drifts against picture on long reels

Drift typically stems from a mismatch between project frame rate and the loaded video's embedded rate.

1. Verify the project frame rate under Project Setup matches the reference MXF.
2. Check the LTC source's sample rate; 48 kHz is mandatory for embedded timecode.
3. Disable "Use system clock for timecode" under Preferences > Timecode.
4. Re-lock the transport against MTC instead of LTC if the source is MTC-capable.

### ADR takes fail to conform after a picture re-cut

Happens when the cue markers are anchored to a removed reel or when conform references a missing EDL.

1. Re-import the new picture and run Edit Mode > Conform from the change list.
2. Confirm cue markers reference the current reel GUID under ADR Manager.
3. Re-run "Re-conform field recorder audio" (Ctrl+Shift+F) after the picture swap.

## FAQ

### Can Nuendo 14 open Cubase projects directly?

Yes, `.cpr` files open in Nuendo 14 with all tracks, inserts, and automation intact. Cubase cannot open `.npr` files, so round-tripping must originate from Cubase.

### Does the Atmos renderer require a separate Dolby license?

Nuendo 14 bundles the Dolby Atmos Renderer integration but not a Dolby production license. Exporting deliverables for theatrical distribution still requires the Dolby Media Producer Suite or an equivalent licensed tool.

### How does Nuendo 14 handle game audio integration with Wwise?

The Game Audio Connect bridge publishes selected events and rendered assets directly into a connected Wwise project over the local loopback interface. FMOD integration works the same way but requires the FMOD Studio bridge plugin installed alongside Nuendo.

## Notes

Nuendo is a registered trademark of Steinberg Media Technologies GmbH. Windows 10 and Windows 11 are trademarks of Microsoft Corporation. All other product names are the property of their respective owners.