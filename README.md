```markdown
# Karen — Desktop AI Assistant (LLM API Client)

A lightweight desktop AI assistant built with **Go + Wails**.  
Karen is a native desktop client for LLM APIs (DeepSeek or any OpenAI-compatible endpoint)  
with local speech recognition (Whisper) and realistic voice output (XTTS v2 / Piper).  
It runs in the system tray, appears as an animated overlay on hotkey, and speaks AI responses aloud.

> **Status:** design / early development  
> **Goal:** minimal latency, realistic voice, minimal resource usage.

---

## ✨ Features

- 🧠 **LLM API client** — DeepSeek (OpenAI-compatible), streaming responses
- 👂 **Local STT** — Whisper.cpp (`ggml-small.bin`), no cloud, no API key
- 🗣️ **TTS output** — XTTS v2 (GPU) or Piper (CPU fallback)
- 🪟 **Frameless overlay UI** — animated orb, HTML/CSS/Canvas
- 📌 **System tray** — hidden in background, zero idle CPU
- ⌨️ **Hotkey / wake-word activation** — overlay pops only when needed
- 🔒 **Private** — speech recognition and TTS run locally

---

## 🧱 Stack

| Layer | Technology | Why |
|---|---|---|
| Language | **Go 1.21+** | single binary, low memory |
| Shell | **Wails v2** | native window via WebView2 (~40 MB) |
| UI | **HTML + CSS + Vanilla JS (Canvas)** | 60 FPS animations, no framework overhead |
| Background | **Wails System Tray** (`StartHidden`, `Frameless`) | lives in tray, window hidden |
| Activation | **Global hotkey** (`gohook`) or wake-word | overlay pops on trigger |
| STT | **`whisper-cli.exe`** + `ggml-small.bin` via `os/exec` | no CGO, 0.5–1 s |
| LLM | **DeepSeek API** via `go-openai` | smart, cheap, streaming |
| TTS | **XTTS v2** (Python FastAPI) / **Piper** | realism / speed |
| Audio capture | **`gen2brain/malgo`** | lightweight mic recording |
| WAV I/O | **`go-audio/wav`** | 16 kHz mono for Whisper |
| Config | **`joho/godotenv`** | API key in `.env` |

---

## 📂 Project Structure

```
Karen/
├── assets/
│   ├── ggml-small.bin          # Whisper model
│   ├── whisper-cli.exe         # Whisper binary
│   ├── piper.exe               # Piper TTS (CPU fallback)
│   └── ru_RU-dmitri.onnx       # Piper voice
├── frontend/
│   ├── src/                    # HTML/CSS/JS (orb, animations)
│   └── wailsjs/                # generated bindings
├── xtts_server/                # Python microservice for XTTS v2
│   └── server.py
├── app.go                      # Go logic exposed to JS
├── main.go                     # window, tray, hotkeys
├── go.mod
└── .env                        # DEEPSEEK_API_KEY
```

---

## 🔄 Pipeline

```
[Hotkey]
   → overlay window appears
   → malgo records rec.wav
   → whisper-cli.exe → text (0.5–1 s)
   → DeepSeek streams answer
   → split by sentences
   → XTTS / Piper generates WAV (0.5–2 s)
   → play while next chunk generates
   → window hides back to tray
```

**Time to first sound:** ~1.5–2 s with XTTS on GPU, ~1 s with Piper.

---

## ⚙️ Requirements

- **Go 1.21+**
- **Node.js LTS** (for Wails frontend build)
- **WebView2** (already present on Windows 10/11)
- **Python 3.10+** — only if using XTTS v2
- **GPU (optional)** — NVIDIA 6+ GB VRAM recommended for XTTS v2
- **MinGW / gcc** — only if building Whisper with CGO (not needed with `whisper-cli.exe`)

---

## 🚀 Installation

### 1. Install Wails

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

### 2. Create the project

```bash
wails init -n Karen -t vanilla
cd Karen
```

### 3. Install Go dependencies

```bash
go get github.com/gen2brain/malgo
go get github.com/go-audio/wav
go get github.com/sashabaranov/go-openai
go get github.com/joho/godotenv
go get github.com/robotn/gohook
```

### 4. Download models

Put the following files into `assets/`:

| File | Source |
|---|---|
| `ggml-small.bin` | https://huggingface.co/ggerganov/whisper.cpp |
| `whisper-cli.exe` | https://github.com/ggerganov/whisper.cpp/releases |
| `piper.exe` + `ru_RU-dmitri.onnx` | https://huggingface.co/rhasspy/piper-voices |

### 5. (Optional) XTTS v2 microservice

```bash
pip install TTS fastapi uvicorn
python xtts_server/server.py
```

Runs on `http://localhost:8000`.

### 6. Configure the API key

Create `.env` in the project root:

```env
DEEPSEEK_API_KEY=sk-your-key-here
```

DeepSeek endpoint: `https://api.deepseek.com`, model: `deepseek-chat`.

### 7. Run

```bash
wails dev
```

---

## 🧪 Usage

1. Launch `Karen.exe` — it starts hidden in the system tray.
2. Press the global hotkey (e.g. `Ctrl+Space`) or say the wake word.
3. The animated orb overlay appears.
4. Speak your question.
5. Karen transcribes, asks the LLM API, and speaks the answer.
6. The overlay hides back to the tray.

---

## ⚡ Performance & Resources

| Configuration | RAM | Time to first sound |
|---|---|---|
| Wails + tray + orb (idle) | ~40–60 MB | — |
| + Whisper `small` | ~1 GB | 0.5–1 s |
| + Piper TTS | ~200 MB | ~1 s total |
| + XTTS v2 (GPU 6+ GB) | ~4–6 GB | 1.5–2 s total |

Idle CPU usage: **~0%** (no continuous mic capture in hotkey mode).

---

## 🎛️ Configuration

| Setting | Location | Default |
|---|---|---|
| DeepSeek key | `.env` | — |
| Whisper model | `assets/ggml-small.bin` | `small` |
| Language | STT/TTS args | `ru` |
| TTS engine | `app.go` | XTTS v2 if GPU, else Piper |
| Hotkey | `main.go` | `Ctrl+Space` |
| Tray icon | `assets/` | — |

---

## 🗺️ Roadmap

- [ ] Wails project scaffold + tray + frameless overlay
- [ ] Microphone capture (`malgo`) → `rec.wav`
- [ ] Whisper transcription via `whisper-cli.exe`
- [ ] DeepSeek streaming integration
- [ ] Sentence-based TTS streaming
- [ ] XTTS v2 microservice (GPU) / Piper fallback (CPU)
- [ ] Animated orb UI (idle / listening / thinking / speaking)
- [ ] Global hotkey activation
- [ ] Wake-word mode (optional, `openWakeWord`)
- [ ] Voice cloning preset (Jarvis-style)

---

## 📝 Notes

- **No CGO needed** if using prebuilt `whisper-cli.exe`.
- **Edge TTS** can replace Piper for a free, more natural cloud voice (requires internet).
- **XTTS v2** requires Python + PyTorch; keep it as an optional microservice to keep the Go binary light.
- Karen is a **desktop client for LLM APIs**, not a standalone AI model. Intelligence comes from DeepSeek (or any OpenAI-compatible endpoint); speech recognition and TTS run locally.
- The app is **Windows-first** (WebView2), but Wails/Go are cross-platform.

---

## 📄 License

MIT — see [LICENSE](LICENSE).
```