# LevelRead — English Reader AI

Read interesting content in English, adapted to your CEFR level (A1-C2). Stateless, fast, no account needed.

## Stack

- **Frontend**: Astro + vanilla TS (static, zero-JS by default)
- **Backend**: Go + Fiber (stateless API)
- **AI**: GroqCloud API (Llama 3.3 70B)
- **News**: RSS feeds (BBC, Reuters)

## Quick start

```bash
# Backend
cd backend
cp .env.example .env   # edit GROQ_API_KEY
go run ./cmd/server

# Frontend
cd frontend
npm install
npm run dev
```

## API

`POST /api/generate`

```json
{ "level": "B1", "topic": "technology", "isNews": false, "length": "short" }
```

## License

MIT
