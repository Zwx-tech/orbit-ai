# local-ai-orbit 🦙📦🛡️

A lightweight, concurrent Terminal User Interface (TUI) written in Go using the **Bubble Tea** framework. `local-ai-orbit` orchestrates local AI inference daemons, channels their log outputs asynchronously via Go channels, and provides an interactive monitoring dashboard directly in your terminal.

## 📎 Info
1. Project is tailormade for my own setup.
2. Project was mainly created using Google's Antigravity cli alongside Gemini 3.5 Flash as a form of active application of my agent skills. Since i am still relativly new to the world of the agentic coding the project may be prone to bugs for which i apologise. 

---

## 🚀 Features

* **Real-time Daemon Monitoring**: Orchestrate and monitor local AI services side-by-side.
* **Non-blocking Concurrency**: Built on native Go goroutines and channels to handle subprocess execution, stdout/stderr piping, and HTTP status probing concurrently.
* **Interactive Terminal Dashboard**: Beautiful, responsive terminal UI using [Bubble Tea](https://github.com/charmbracelet/bubbletea) and styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss).
* **Configurable Setup**: Move all system-specific paths (like models, local tools, container configurations) into a Git-ignored `config.json` file.
* **Script Creator Wizard**: Quickly generate bash scripts to boot `llama-server` instances with customized parameterization (Model selection, Context size, GPU Offload layers, Batch size, Parallel execution, KV cache quantization, and Flash Attention).
* **Persistent Default Run**: Set and persist default startup scripts that activate when launching the dashboard.

---

## 🛠️ Orchestrated Services

By default, the dashboard is configured to run and probe:
1. **Ollama 🦙**: Local LLM orchestrator running standard Llama models.
2. **Llama Server 📦**: High-performance model server (typically running in a containerized container like Toolbx or locally).
3. **OpenViking Server 🛡️**: Performance-oriented Viking UI server & routing daemon.

---

## ⚙️ Configuration & GitHub Safety

To keep local paths and usernames (like `/home/username`) safe from public repositories, the project uses a configuration file `config.json`. 

### 1. Prerequisites
Copy the provided example file to create your local config file:
```bash
cp config.json.example config.json
```

### 2. Properties
Configure the following options in `config.json`:
* `services`: An array configuring each daemon's details (command args, port, icon, color, health probe path, etc.)
* `hermes_path`: Path to your Hermes TUI client binary (supports `~` path expansion).
* `llama_server_path`: Path to `llama-server` binary on your machine.
* `models_dir`: The directory holding your `.gguf` model files.
* `scripts_dir`: The directory where generated shell scripts are saved and read.

All paths starting with `~` are dynamically expanded to your runtime home directory.

---

## 📦 Getting Started

### Build from Source
Ensure you have Go installed (version 1.24+ recommended).

1. Clone this repository.
2. Setup your configuration file:
   ```bash
   cp config.json.example config.json
   ```
3. Compile the application:
   ```bash
   go build -o local-ai-orbit main.go
   ```
4. Run the TUI:
   ```bash
   ./local-ai-orbit
   ```

---

## 🎹 Keyboard Controls

* `Tab` / `Shift+Tab`: Switch focus between Sidebar, Viewport, and Context Scripts panel.
* `Up` / `Down` or `k` / `j`: Navigate sidebar services, script list, or scroll wizard options.
* `Enter` / `Space`: Select, start/stop highlighted service, toggle dropdowns, or execute buttons.
* `c`: Clear log viewport buffer for the currently focused service.
* `d`: Mark selected script as the persistent default script.
* `r`: Trigger manual health probe check across all services.
* `q` / `Ctrl+C`: Gracefully stop all active subprocesses and exit the TUI.

---

## 🏗️ Architecture

```mermaid
graph TD
    A[Bubble Tea TUI Engine] -->|Start / Stop Command| B(Service Manager)
    B -->|bufio.Scanner| C(Stdout / Stderr Pipe)
    C -->|Go Channel| A
    A -->|Health Probe Tick| D(HTTP Prober)
    D -->|Get Health Endpoint| A
```

`local-ai-orbit` utilizes Go's native process group control (`SysProcAttr.Setpgid = true`) ensuring that whenever the TUI exits (even during an unexpected terminal crash or SIGINT), all background subprocesses and container instances are cleaned up.
