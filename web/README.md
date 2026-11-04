# Emergenzix Web

Mobile-first dashboard for the Emergenzix API. The first interface supports strategy creation, a synthetic-data sample backtest, paper orders, positions, and saved activity.

## Run locally

Start the backend first by following the root README. Then:

```bash
cd web
npm install
EMERGENZIX_API_URL=http://127.0.0.1:8000 npm run dev
```

Open http://127.0.0.1:3000.

The local strategy-evolution workbench is available at
http://127.0.0.1:3000/evolution. Its current UI prototype focuses on the
population funnel, immutable strategy identity, separate simulation runs,
evidence gates, and elimination reasons. Every displayed metric is visibly
marked as sample UI data until a read-only research-ledger backend is connected.
Cloud execution and human verdict controls remain disabled.

On PowerShell:

```powershell
$env:EMERGENZIX_API_URL = "http://127.0.0.1:8000"
npm run dev
```

The Next.js rewrite proxies browser requests to the FastAPI service, avoiding a direct browser-to-backend URL dependency. Set `EMERGENZIX_API_URL` to the private backend address reachable by the Next.js server.

## Important

- The sample backtest uses generated synthetic bars, not historical exchange data.
- Paper orders use the reference price entered in the form and never contact an exchange.
- Visitor access is viewer-only. Research mutations require the separate operator boundary; keep both services on localhost or a protected private network during development.
