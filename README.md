# creamchart-api

Go backend API for CreamChart (Auth & Signing, ready for Render and Google Cloud Run).

## Endpoints
- `GET /health`
- `POST /api/v1/auth/signup`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/google`
- `POST /api/v1/auth/check-username`
- `POST /api/v1/auth/forgot-password`
- `GET /api/v1/auth/me`

## Local Development
1. Copy `.env.example` to `.env` and fill in your credentials.
2. Run:
   ```bash
   go run .
   ```
