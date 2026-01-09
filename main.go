package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
	Error string `json:"error,omitempty"`
}

type OpenRouterRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type OpenRouterResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

var apiKey string

// new model options
var tmpl = template.Must(template.New("index.html").Parse(`<!DOCTYPE html>
<html lang="en" class="h-full">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Kanayo Agent Chat</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <style>
        body { background: #0f172a; color: #e2e8f0; }
        #messages { scroll-behavior: smooth; }
        .markdown-content p { margin: 0.5rem 0; }
        .markdown-content code { 
            background: #1e293b; 
            padding: 0.2rem 0.4rem; 
            border-radius: 0.25rem; 
            font-size: 0.875rem;
        }
        .markdown-content pre {
            background: #1e293b;
            padding: 1rem;
            border-radius: 0.5rem;
            overflow-x: auto;
            margin: 1rem 0;
        }
        .markdown-content pre code {
            background: transparent;
            padding: 0;
        }
    </style>
</head>
<body class="h-full flex flex-col">
    <div class="bg-slate-800 p-4 shadow-lg">
        <div class="max-w-4xl mx-auto flex items-center justify-between">
            <h1 class="text-2xl font-bold">🤖 Kanayo Agent Chat</h1>
            <select id="model-select" class="bg-slate-700 text-white px-4 py-2 rounded-lg border border-slate-600 focus:outline-none focus:ring-2 focus:ring-slate-500">
                <option value="meta-llama/llama-3-8b-instruct:free">Meta Llama 3 8B (Free)</option>
                <option value="mistralai/mistral-7b-instruct:free">Mistral 7B Instruct (Free)</option>
                <option value="xiaomi/mimo-v2-flash:free">Xiaomi MiMo V2 Flash (Free)</option>
            </select>
        </div>
    </div>

    <div id="messages" class="flex-1 overflow-y-auto p-6 max-w-4xl mx-auto w-full">
        <div class="text-center text-slate-500 mb-4">💬 Chat started — type a message!</div>
    </div>

    <div class="bg-slate-800 p-4 border-t border-slate-700">
        <div class="max-w-4xl mx-auto flex gap-3">
            <input id="input" type="text" placeholder="Type your message..." 
                   class="flex-1 bg-slate-700 px-4 py-3 rounded-lg focus:outline-none focus:ring-2 focus:ring-slate-500 border border-slate-600">
            <button id="send" class="bg-blue-600 hover:bg-blue-500 px-6 py-3 rounded-lg font-medium transition-colors">
                Send
            </button>
            <button id="clear" class="bg-red-900/50 hover:bg-red-800/70 px-6 py-3 rounded-lg font-medium transition-colors">
                Clear
            </button>
        </div>
    </div>

    <script>
        const messagesDiv = document.getElementById('messages');
        const input = document.getElementById('input');
        const sendBtn = document.getElementById('send');
        const clearBtn = document.getElementById('clear');
        const modelSelect = document.getElementById('model-select');

        let history = [
            { role: "system", content: "You are a helpful and friendly assistant." }
        ];

        function addMessage(role, content) {
            const messageWrapper = document.createElement('div');
            messageWrapper.classList.add('mb-4', 'flex', 'w-full');
            
            if (role === 'user') {
                messageWrapper.classList.add('justify-end');
            }

            const bubble = document.createElement('div');
            bubble.classList.add('max-w-2xl', 'p-4', 'rounded-2xl', 'shadow-lg');

            if (role === 'user') {
                bubble.classList.add('bg-blue-600', 'text-white');
            } else {
                bubble.classList.add('bg-slate-800', 'border', 'border-slate-700');
            }

            // Format content with basic markdown support
            const formattedContent = formatContent(content);
            bubble.innerHTML = formattedContent;
            
            messageWrapper.appendChild(bubble);
            messagesDiv.appendChild(messageWrapper);
            messagesDiv.scrollTop = messagesDiv.scrollHeight;
        }

        function formatContent(text) {
            // Basic markdown formatting
            text = escapeHtml(text);
            
            // Code blocks
            text = text.replace(/` + "`" + `` + "`" + `` + "`" + `(\w+)?\n([\s\S]*?)` + "`" + `` + "`" + `` + "`" + `/g, 
                '<pre><code>$2</code></pre>');
            
            // Inline code
            text = text.replace(/` + "`" + `([^` + "`" + `]+)` + "`" + `/g, '<code>$1</code>');
            
            // Bold
            text = text.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
            
            // Italic
            text = text.replace(/\*([^*]+)\*/g, '<em>$1</em>');
            
            // Line breaks
            text = text.replace(/\n/g, '<br>');
            
            return text;
        }

        function escapeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        function addLoadingMessage() {
            const messageWrapper = document.createElement('div');
            messageWrapper.classList.add('mb-4', 'flex', 'w-full');
            messageWrapper.id = 'loading-message';

            const bubble = document.createElement('div');
            bubble.classList.add('max-w-2xl', 'p-4', 'rounded-2xl', 'shadow-lg', 'bg-slate-800', 'border', 'border-slate-700');
            bubble.innerHTML = '<div class="flex items-center gap-2"><div class="animate-pulse">●</div><div class="animate-pulse" style="animation-delay: 0.2s">●</div><div class="animate-pulse" style="animation-delay: 0.4s">●</div></div>';
            
            messageWrapper.appendChild(bubble);
            messagesDiv.appendChild(messageWrapper);
            messagesDiv.scrollTop = messagesDiv.scrollHeight;
        }

        function removeLoadingMessage() {
            const loading = document.getElementById('loading-message');
            if (loading) loading.remove();
        }

        async function sendMessage() {
            const userMsg = input.value.trim();
            if (!userMsg) return;

            addMessage('user', userMsg);
            input.value = '';
            sendBtn.disabled = true;
            sendBtn.textContent = 'Sending...';

            history.push({ role: "user", content: userMsg });

            addLoadingMessage();

            try {
                const res = await fetch('/chat', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        model: modelSelect.value,
                        messages: history
                    })
                });

                const data = await res.json();
                removeLoadingMessage();

                if (data.error) {
                    addMessage('assistant', '❌ Error: ' + data.error);
                } else {
                    addMessage('assistant', data.reply);
                    history.push({ role: "assistant", content: data.reply });
                }
            } catch (error) {
                removeLoadingMessage();
                addMessage('assistant', '❌ Network error: ' + error.message);
            }

            sendBtn.disabled = false;
            sendBtn.textContent = 'Send';
            input.focus();
        }

        sendBtn.addEventListener('click', sendMessage);
        input.addEventListener('keypress', e => {
            if (e.key === 'Enter') sendMessage();
        });

        clearBtn.addEventListener('click', () => {
            history = [{ role: "system", content: "You are a helpful and friendly assistant." }];
            messagesDiv.innerHTML = '<div class="text-center text-slate-500 mb-4">💬 Conversation cleared — start typing!</div>';
        });

        // Focus input on load
        input.focus();
    </script>
</body>
</html>`))

func main() {
	apiKey = os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ OPENROUTER_API_KEY environment variable not set")
	}

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/chat", handleChat)

	fmt.Println("🚀 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

func handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid JSON: "+err.Error())
		return
	}

	// Default fallback to Llama 3 8B if no model is selected
	if req.Model == "" {
		req.Model = "meta-llama/llama-3-8b-instruct:free"
	}

	// Call OpenRouter API
	reply, err := callOpenRouter(req.Model, req.Messages)
	if err != nil {
		jsonError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ChatResponse{Reply: reply})
}

func callOpenRouter(model string, messages []Message) (string, error) {
	requestBody := OpenRouterRequest{
		Model:    model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("HTTP-Referer", "http://localhost:8080")
	req.Header.Set("X-Title", "OpenRouter Chat")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var openRouterResp OpenRouterResponse
	if err := json.Unmarshal(body, &openRouterResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	if openRouterResp.Error != nil {
		return "", fmt.Errorf("OpenRouter error: %s", openRouterResp.Error.Message)
	}

	if len(openRouterResp.Choices) == 0 {
		return "", fmt.Errorf("no response from model")
	}

	return openRouterResp.Choices[0].Message.Content, nil
}

func jsonError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(ChatResponse{Error: msg})
}
