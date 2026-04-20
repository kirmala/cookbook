Frontend quick notes

- Developed with Vite + React + TypeScript + Tailwind.
- Run locally:

```bash
cd frontend
npm install
npm run dev
```

The frontend expects the backend API to be available at the same origin under `/api` paths; when using docker-compose the frontend is served by nginx and the browser will access backend at http://localhost:8080.
