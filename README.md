# Linux Server Management Panel — Backend (panel_backend)

> **Undergraduate Graduation Design & Thesis Defense Project (本科毕业设计 / 毕业答辩项目)**  
> **Institution:** College of Software, Jilin University (吉林大学软件学院)  
> **Major:** Software Engineering, Class of 2024 (2020级软件工程 · 14 Credits, Score: 88/100)  
> **Author:** Haipeng Wang (王海鹏)  
> **Companion Frontend:** [iilloo/panel_frontend](https://github.com/iilloo/panel_frontend)

---

## Project Overview | 项目简介

This repository hosts the Go backend for a **Web-Based Linux Server Management Panel**, developed and defended as my undergraduate graduation thesis project at Jilin University (2024). It provides real-time host resource monitoring, an interactive browser-based Bash terminal, SSE-powered file management, secure expiring downloads, persistent cron scheduling, and JWT-protected REST/WebSocket APIs.

本项目为 **吉林大学软件学院 2024 届软件工程本科毕业设计（毕业答辩项目）** 的后端服务，基于 **Go (Gin + GORM)** 实现，提供 Linux 主机实时监控、浏览器交互式 Bash 终端、SSE 实时进度文件管理、HMAC 签名下载、持久化秒级定时任务以及 JWT 鉴权体系。

---

## Core Features | 核心功能

- **Concurrent Real-Time Host Telemetry (并发实时主机监控)**  
  Directly parses Linux `/proc/stat`, `/proc/meminfo`, and `/proc/cpuinfo` alongside `gopsutil` (filtering virtual interfaces such as `lo`, `docker`, `veth`, `br-` for accurate physical NIC throughput). Orchestrates 5 concurrent goroutines with `sync.WaitGroup` and streams structured metrics over WebSocket.
- **Interactive Web Terminal over PTY & WebSocket (交互式 Web 终端)**  
  Integrates `creack/pty` with Gorilla WebSocket to bridge a live Bash pseudo-terminal with the frontend `xterm.js` client, supporting bidirectional streaming, dynamic window resizing (`ptyInfo`), and PTY lifecycle recovery on disconnect.
- **File Manager with SSE Progress & Signed Downloads (文件管理与流式传输)**  
  Supports full directory/file CRUD, atomic recursive folder-size calculation (`filepath.WalkDir`), real-time multi-file/folder upload and copy progress streamed via **Server-Sent Events (SSE)** using Go channels and `sync.Map`, and recursive ZIP packaging downloads protected by expiring **HMAC-SHA256** signatures.
- **Persistent Cron Task Scheduler (持久化秒级定时任务)**  
  Uses `robfig/cron/v3` (second-level precision) backed by MySQL/GORM auto-reload on startup, with `sync.Mutex` guarding concurrent add/update/delete operations.
- **Auth & Middleware Pipeline (鉴权与中间件体系)**  
  Layered Gin middleware covering CORS, JWT authentication with automatic 2-hour token refresh across both HTTP requests and WebSocket handshakes, **bcrypt** password hashing, request logging, and custom `logrus` formatting and log-rotation hooks.

---

## Tech Stack | 技术栈

| Layer | Technologies |
| :--- | :--- |
| Language & Web | Go 1.21, Gin, Gorilla WebSocket, Server-Sent Events (SSE) |
| Database & ORM | MySQL, GORM |
| System & Scheduling | Linux `/proc`, `gopsutil`, `creack/pty`, `robfig/cron/v3` |
| Security & Logging | `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, HMAC-SHA256, Logrus |
| Config | YAML (`settings.yaml`) |

---

## Project Structure | 目录结构

```text
panel_backend/
├── api/v1/          # HTTP & WebSocket handlers (login, filesys, host_status, cron, user)
├── config/          # Typed YAML config structs
├── core/            # Initializers (config, MySQL, JWT, Logrus, PTY bash, cron)
├── global/          # Shared runtime instances & concurrency primitives
├── middleWare/      # CORS, DELETE override, JWT auth/refresh, logging middleware
├── models/          # GORM models & request/response structs
├── repository/      # Database access layer (user, timing tasks)
├── routers/         # Route registration
├── services/        # Business logic (telemetry, PTY terminal, SSE file manager, auth)
├── utils/           # JWT utilities & custom Logrus format/rotation hooks
├── settings.yaml    # Template configuration (replace placeholders before running)
└── main.go          # Application entry point
```

---

## Quick Start | 快速启动

> **Prerequisites:** Linux host (required for `/proc/*` & `creack/pty`), Go 1.21+, MySQL 8.0+.

```bash
# 1. Configure database & JWT secret in settings.yaml
#    (Replace CHANGE_ME placeholders with your own values)

# 2. Install dependencies & run
go mod tidy
go run main.go
```

---

## Security Hardening Notes | 安全加固记录

As part of post-defense repository cleanup for public portfolio review:
- Replaced plaintext password comparison/storage with **bcrypt** hashing in login and password-update flows, and expanded the `User.Password` column to `size:100`.
- Removed plaintext password output from server logs.
- Replaced global download-signature state with a concurrency-safe per-signature `sync.Map` with lazy expiration cleanup and constant-time `hmac.Equal` verification.
- Sanitized hardcoded development credentials in `settings.yaml` to placeholders.

---

## License / Note

Academic graduation design project (Jilin University, 2024). Intended for learning, technical review, and demonstration purposes.
