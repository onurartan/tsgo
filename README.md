# Tsgo: Single-File Fullstack Experiment

Tsgo is a technical experiment born from a simple question: "What if we could write Go backend logic and React frontend components in the exact same file?"

It is a unified environment where **Go**, **TypeScript**, and **React** coexist within a custom `.tsgo` extension. A custom compiler parses this hybrid syntax, handles the transpilation, and serves the entire application as a single cohesive unit.

**Disclaimer**: This is purely a technical experiment for educational purposes and personal fun. It is **not** a production-ready framework, a serious library, or something you should use to build the next unicorn startup. It's about pushing the boundaries of file parsing and having a good time with Go.

---


## What this is (and isn’t)

**Tsgo is:**
- An experiment in single-file full-stack development
- A custom Go-based compiler playground
- A way to explore Go + React integration

**Tsgo is not:**
- ❌ A production framework
- ❌ A library
- ❌ A serious alternative to existing stacks

Think of it as a technical sandbox.

---

## Why `.tsgo`?

The idea came from a simple question:

> “Do backend and frontend really need to live in separate worlds?”

Tsgo experiments with combining:
- Go’s performance and concurrency model
- React’s component-based UI approach

…without multiple repositories, shared packages, or heavy boilerplate.

---

## Core idea

A `.tsgo` file can contain:

- Regular Go server code
- `client import (...)` blocks for frontend dependencies
- `client func Component()` definitions written in TypeScript / React
- Shared data models defined once in Go

A small Go-based engine handles:
- Separating `server` and `client` sections
- Generating TypeScript interfaces from Go structs
- Bundling the React code using `esbuild`
- Passing server data into React components at runtime

---

## How It Works

The Tsgo compiler performs a multi-stage orchestration to bring the file to life:

1. **Isolation**: It identifies blocks marked as `server` or `client`. Server code stays in Go; client code is extracted as TypeScript.
2. **Interface Generation**: It scans your Go `structs` and builds matching TypeScript `interfaces`, ensuring type safety across the network bridge.
3. **Bundling**: It triggers `esbuild` to bundle React components, icons, and libraries into a minified `bundle.js`.
4. **Data Injection**: The Go server renders the initial HTML and injects the server-side state into the client via Base64-encoded props, allowing for immediate "hydration."

---

## Structure at a glance

```txt
server code   → Go
client code   → React + TypeScript
Render()      → Go → React data bridge
```

All of this lives inside a single `.tsgo` file.

---

## Syntax Overview

### Functional Blocks

A `.tsgo` file is organized into clear logical segments:

* **Go Backend**: Standard Go code for processing data, managing databases, and handling server-side logic.
* **`client import (...)`**: A dedicated block to define your frontend dependencies (React hooks, UI libraries, etc.).
* **`client func Component(props)`**: React components written directly in TypeScript syntax.
* **`Render("Component", data)`**: The primary bridge used to send Go data into the React UI.

---

## Examples

Check the `examples/` directory to see the experiment in action:

### Server Panel (`index.tsgo`)

A comprehensive management dashboard designed to test high-density data rendering.

* **Server-Side Pagination**: Uses Go Generics to handle large datasets efficiently.
* **Real-time Telemetry**: Visualizes server metrics with live-updating graphs.
* **Management Tools**: Handles instance lifecycle and system configurations.

Features include:

* Real-time metric simulation
* Instance creation and removal
* A fake terminal interface
* Activity logs
* Basic configuration screens


Everything is in-memory and demo-only.

#### Screenshots

![Overview](assets/index-overview.png)
![Instances](assets/index-instances.png)
![Console](assets/index-deployment.png)

### Real-Time Chat (`chat.tsgo`)

A simple WebSocket-based chat application.
A low-latency messaging experiment utilizing persistent connections.

* **WebSocket Engine**: Built with Go routines and channels for high concurrency.
* **Dynamic Rooms**: Support for instant group creation and invite links via `?groupId=`.
* **Zombie Cleanup**: Custom logic to manage and prune stale connections automatically.

It demonstrates:

* WebSocket handling with goroutines and channels
* Room-based messaging
* URL-based room joining
* A modern React UI with animations

The focus here is showcasing Go’s concurrency model in a single-file setup.

#### Screenshots

![Login](assets/chat-login.png)
![Chat Room](assets/chat-room.png)

---

## Getting Started

### Prerequisites

* **Go 1.20+**
* **Node.js & npm** (specifically for `esbuild` bundling)
* **Package Dependencies**: Run `go mod tidy` to grab `gorilla/websocket`, `fatih/color`, and `spinner`.

### Setup

```bash
npm install
go mod tidy

```

### Run

Use the `Makefile` to launch the specific demo environments:

```bash
# Run the server panel demo
make run

# Run the WebSocket chat demo
make run-chat
```

---

## Why build something like this?

Because not every project needs to be practical.

Tsgo exists to:

* Explore new ideas
* Learn by building
* Question common full-stack conventions

---

## Final notes

Tsgo is intentionally:

* experimental
* minimal
* slightly unconventional

Feel free to explore the code, break things, and adapt ideas from it.

