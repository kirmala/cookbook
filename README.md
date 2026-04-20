# Cookbook — Recipe Book

This repository contains a minimal implementation of the "Книга рецептов" backend (Go) and frontend (TypeScript + Tailwind), with Postgres database and docker-compose orchestrating services.

What is included
- Backend: Go, chi router, slog logging, repository/usecase/transport structure.
- Migrations: goose SQL migration at `backend/migrations/00001_init.sql`.
- Frontend: Vite + React + TypeScript + Tailwind scaffold (minimal).
- Docker: `docker-compose.yml` to run Postgres, backend and frontend.

How to run
1. Build and run everything with Docker Compose:

```bash
docker compose up --build
```

2. The backend listens on http://localhost:8080, frontend on http://localhost:5173 (served via nginx on port 5173 in this setup).

Notes
- Migrations: goose is referenced in `go.mod`; you can run migrations from within the backend container or locally using goose against the Postgres DB.
- This is a scaffold implementing main functional requirements: product and dish CRUD, KBJU calculation, macro parsing, flags enforcement and prevention of product deletion when used in dishes.


ссылки на картинки с едой:
картофель
https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcReekU3CIH2FI0r4EbzyLJDhwzgQ8grDoib2BcUzcOCJf9cjV5sztZ7iSmJ4HFBjJ7CjxOBw5sGPM68RA95a3SM7L_2rBtTGJ7rr2M4al6l&s=10
мясо
https://www.agroinvestor.ru/upload/iblock/e98/e988733d66c28fc5a9f83ed8bf2f7897.jpg
вода
https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcT2cauBVrnQ7OLDWnRvRhUId4_ejSC90ReZqw&s
свекла
https://buyafruit.ru/d/svekla-frukty-v-podarok-dostavka.jpg
шоколад
https://avatars.mds.yandex.net/get-vertis-journal/4212087/b7b1a08d-f024-4765-97f2-95dbab20dacd.jpeg/1600x1600
мармелад
https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTrXGUzzfeUeJpemU48BBWIV0EAL9BjMICGWw&s

борщ
https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTi4nPWaANLACZOwja2hEdl7de4brOyEvayrg&s
борщ веганский
https://images.gastronom.ru/kHPPEi96K1CTtwIL04iWDgVs0nvHUPWV0z7OVD05dJw/pr:recipe-cover-image/g:ce/rs:auto:0:0:0/L2Ntcy9hbGwtaW1hZ2VzLzIyOGVmMjEzLTdjZTEtNGE2NS04ZjFiLTY3ZjdhYzk3NTNiYy5qcGc.webp
