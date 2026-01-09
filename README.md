# Kanayo-Agent-Chat
Kanayo Agent Chat is a lightweight, self-hosted web chat application built in Go that provides a clean, modern interface for interacting with AI models via the OpenRouter API. It allows users to select from free-tier models (e.g., Meta Llama 3 8B, Mistral 7B, Xiaomi MiMo V2) and engage in conversational chats with persistent history. The app is designed for local development/testing and requires only an OpenRouter API key to run.

The project demonstrates a full-stack minimal chat client: a Go backend proxies requests to OpenRouter, while the frontend handles dynamic message rendering, loading states, and conversation management entirely in vanilla JavaScript (no external frameworks).

Key Deliverables

* Single executable Go server (main.go) that:
* Serves a responsive HTML chat interface at http://localhost:8080.
* Handles /chat POST endpoint to forward messages to OpenRouter.
* Validates requests, manages conversation history, and returns formatted replies.
* Falls back to a default model if none is selected.

Technical Stack

* Backend: Go (Golang) with standard library HTTP server
* Frontend: Vanilla JavaScript + Tailwind CSS
* API Integration: OpenRouter AI API
* Port: Runs on localhost:8080

Future Scope

* Streaming responses: Implement SSE or WebSocket support for real-time token streaming (typing effect).
* Expanded model support: Add paid/premium models, search/filter options, and model metadata (cost, speed).
* Persistence: Save chat histories to local files or a database; add user accounts for multi-session support.
* Multimodal features: Support image uploads and vision-capable models.
* Enhanced UI/UX: Dark/light theme toggle, mobile optimizations, message editing, copy buttons, export chat.
* Deployment ready: Dockerfile, configuration via flags/env, reverse proxy support (e.g., Caddy/Nginx).
* Local model fallback: Optional integration with Ollama or other local LLMs for offline use.
* Analytics & safety: Rate limiting, usage tracking, content filtering options.
