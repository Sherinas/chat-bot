# 🚀 AI Chat Application (Go + Gin + WebSocket + OpenAI)

This project is a real-time AI chat application built with **Golang**, **Gin framework**, **WebSockets**, and **OpenAI API**.  
It allows users to connect via a WebSocket and chat with an AI model (ChatGPT).

---

## ✨ Features
- 🔌 Real-time communication using **WebSockets**
- 🤖 AI-powered responses from **OpenAI GPT**
- ⚡ Built with **Gin** (lightweight, fast, minimal)
- 🔒 Secure API key handling with `.env`
- 🛠 Easy to extend for multiple clients

---

## 📂 Project Structure
├── main.go # Entry point
├── handlers/ # WebSocket & API handlers
│ └── websocket.go
├── services/ # Business logic
│ └── openai.go
├── .env # API key configuration
├── go.mod
└── README.md

yaml
Copy
Edit

---

## ⚙️ Setup & Installation

### 1. Clone the repository
```bash
git clone https://github.com/your-username/ai-chat-app.git
cd ai-chat-app
2. Install dependencies
bash
Copy
Edit
go mod tidy
3. Add your OpenAI API key
Create a .env file in the root folder:

ini
Copy
Edit
OPENAI_API_KEY=your_api_key_here
4. Run the server
bash
Copy
Edit
go run main.go
Server will start on http://localhost:8080

🔌 WebSocket Usage
Connect to the WebSocket endpoint:

bash
Copy
Edit
ws://localhost:8080/ws
Send a message:

json
Copy
Edit
{
  "message": "Hello AI!"
}
Receive AI response:

json
Copy
Edit
{
  "response": "Hello! How can I help you today?"
}
📦 Dependencies
Gin - Web framework

Gorilla WebSocket - WebSocket library

go-openai - OpenAI client

godotenv - Load .env file

🚀 Future Improvements
 Support multiple clients in rooms

 Add authentication

 Save chat history

 Frontend UI (React/Vue/Angular)

📝 License
This project is licensed under the MIT License. See LICENSE for details.

🤝 Contributing
Contributions are welcome! Please fork the repo and submit a PR.
