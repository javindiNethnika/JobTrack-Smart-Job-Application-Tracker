# CareerPilot AI

CareerPilot AI is a local-first career assistant built with Go, React, PostgreSQL, and Ollama. It helps job seekers review resumes, compare their experience with job descriptions, identify skill gaps, plan career goals, practice interviews, and organize job applications.

## Features

- Secure registration and login using bcrypt password hashes and signed, expiring JWTs.
- Ollama-powered resume feedback, job-description matching, skill-gap analysis, career guidance, interview practice, and career roadmaps.
- Private application tracker with status updates and dashboard totals for applications, interviews, and offers.
- PostgreSQL persistence through GORM, with schema migrations on API startup.
- React and TypeScript single-page interface.

## Architecture

```text
React + TypeScript (Vite)
          │
          ▼
       Go + Gin API ───── PostgreSQL
          │
          ▼
       Ollama AI
```

## Run with Docker Compose

Requirements: Docker Compose v2 and enough local resources for an Ollama model.

```sh
cp .env.example .env
```

Edit `.env` and set `POSTGRES_PASSWORD` and a unique `JWT_SECRET` of at least 32 characters. Then start the services and download the default model:

```sh
docker compose up --build -d
docker compose exec ollama ollama pull llama3.2
```

Open the frontend at <http://localhost:5173>. The API health check is available at <http://localhost:8080/health>. Set `OLLAMA_MODEL` in `.env` to use another model supported by your Ollama installation. Stop the services with `docker compose down`; `docker compose down -v` also removes the database and model data.

## Run locally

Requirements: Go 1.26+, Node.js 24+, PostgreSQL, and Ollama.

Create a database, export the following environment variables, and start the API:

```sh
export DATABASE_URL='postgres://careerpilot:<password>@localhost:5432/careerpilot?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export OLLAMA_URL='http://localhost:11434'
export OLLAMA_MODEL='llama3.2'
cd backend
go run ./cmd/api
```

In another terminal, install frontend dependencies and run Vite:

```sh
cd frontend
npm ci
npm run dev
```

The Vite development server proxies `/api` requests to `http://localhost:8080`.

## API overview

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | API health check |
| `POST` | `/api/auth/register` | Create an account |
| `POST` | `/api/auth/login` | Sign in |
| `POST` | `/api/resume/analyze` | Analyze `resume_text` |
| `POST` | `/api/jobs/match` | Compare `resume_text` with `job_description` |
| `POST` | `/api/skills/gaps` | Compare `current_skills` with a `target_role` |
| `POST` | `/api/assistant` | Ask a career question in `message` |
| `POST` | `/api/interview` | Generate a question for `role` or evaluate an `answer` |
| `POST` | `/api/roadmap` | Create a plan for `career_goal` and optional `current_skills` |
| `GET`, `POST` | `/api/applications` | List or add the signed-in user's applications |
| `PUT`, `DELETE` | `/api/applications/:id` | Update or remove an owned application |
| `GET` | `/api/dashboard` | Get application, interview, and offer totals |

All `/api` endpoints other than registration and login require an authorization header carrying the JWT. AI responses are generated on demand and are not stored. Requests are limited to 1 MiB; individual AI inputs have additional limits.

## Checks

```sh
cd backend && go test ./...
cd frontend && npm run build
```

## License

MIT. See [LICENSE](LICENSE).
