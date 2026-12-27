# ServiceWatch — Frontend (React + Vite)

```bash
npm install
npm run dev        # http://localhost:5173  (needs the Go API on :8080)
npm run build      # production build in dist/
npm run lint
```

In development Vite forwards every `/api` request to `http://localhost:8080`
(see `vite.config.js`), so no CORS setup is needed.
For a separately hosted API, copy `.env.example` to `.env` and set `VITE_API_URL`.
