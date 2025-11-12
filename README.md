# Crowd - Decentralized API/MCP Marketplace based on x402

A full-stack application for creating, managing, and monetizing APIs with Solana blockchain integration and MCP (Model Context Protocol) support.

Video
https://youtu.be/_yoWZIrAvUQ?si=8WCW_8sVqjvT5URy

## How it work?
![alt text](image.png)

Its using external API as a Service
Emmbedding all API routes into one database to use them
After expose this fresh API to end user without any changes to them

The user itself don't need to select a new API each time
Semantic search will help to find the best API for user and AI also can use it
(That's why we use OpenAPI key)
![alt text](image-1.png)
### API Developers

Simply import your swagger API or add API manually, set prices and you'll set!

### Clients

Go on website, attach a wallet, create new API Key, add MCP to your LLM Chat bot and use it!


## 🏗️ Architecture

### Backend (Go)
- **Framework**: Fiber v2.52.9
- **Dependency Injection**: Uber FX
- **Database**: PostgreSQL with pgvector extension
- **ORM**: SQLC for type-safe SQL queries
- **Cache**: Redis
- **Storage**: MinIO (S3-compatible)
- **Blockchain**: Solana integration
- **Authentication**: JWT-based auth with Telegram login
- **API Documentation**: Swagger/OpenAPI

### Frontend (Next.js)
- **Framework**: Next.js 16 (App Router)
- **UI Library**: shadcn/ui + Radix UI
- **Styling**: Tailwind CSS v4
- **Internationalization**: next-intl
- **Wallet Integration**: Solana Wallet Adapter
- **Authentication**: NextAuth v5
- **State Management**: React Hook Form + Zod validation

## 📁 Project Structure

```
crowd/
├── backend/                 # Go backend service
│   ├── cmd/                # Application entry points
│   ├── internal/           # Internal packages
│   │   ├── server/        # HTTP server modules
│   │   │   ├── auth/      # Authentication module
│   │   │   ├── apikeys/   # API key management
│   │   │   ├── mcp/       # MCP protocol support
│   │   │   └── core/      # Core server setup
│   │   ├── pkg/           # Shared packages
│   │   └── utils/         # Utility functions
│   ├── db/                # Database layer
│   │   ├── migrations/    # Database migrations
│   │   ├── queries/       # SQL queries
│   │   └── gen/           # Generated SQLC code
│   └── docs/              # Swagger documentation
│
└── frontend/              # Next.js frontend
    ├── src/
    │   ├── app/          # App Router pages
    │   │   ├── [locale]/ # Internationalized routes
    │   │   ├── api/      # API routes
    │   │   └── actions/  # Server actions
    │   ├── components/   # Reusable UI components
    │   ├── lib/          # Utility libraries
    │   └── types/        # TypeScript types
    └── messages/         # i18n translation files
```

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.25+ (for local development)
- Node.js 20+ & pnpm (for local development)

### Using Docker Compose (Recommended)

1. Clone the repository:
```bash
git clone <repository-url>
cd crowd
```

2. Start all services:
```bash
docker-compose up -d
```

This will start:
- Backend API (http://localhost:8080)
- Frontend (http://localhost:3000)
- PostgreSQL with pgvector
- Redis
- MinIO

3. Access the application:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- API Documentation: http://localhost:8080/swagger
- MinIO Console: http://localhost:9001

### Local Development

#### Backend

1. Navigate to backend directory:
```bash
cd backend
```

2. Copy environment template:
```bash
cp .env.template .env
```

3. Install dependencies:
```bash
go mod download
```

4. Run database migrations:
```bash
dbmate up
```

5. Generate SQLC code:
```bash
sqlc generate
```

6. Run with hot reload:
```bash
air
```

#### Frontend

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Copy environment template:
```bash
cp env.example.txt .env
```

3. Install dependencies:
```bash
pnpm install
```

4. Run development server:
```bash
pnpm dev
```

## 🔧 Configuration

### Backend Environment Variables
- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` - Database configuration
- `REDIS_HOST`, `REDIS_PORT` - Redis configuration
- `JWT_SECRET` - JWT signing secret
- `OPENAI_EMBEDDING_MODEL` - OpenAI model for embeddings
- `X402_FACILITATOR_URL` - Payment facilitator URL
- `X402_ASSET` - Solana token address

### Frontend Environment Variables
- `NEXT_PUBLIC_API_URL` - Backend API URL
- `NEXTAUTH_SECRET` - NextAuth secret
- `NEXTAUTH_URL` - Application URL

## 📚 Key Features

- **API Marketplace**: Create, publish, and monetize APIs
- **Blockchain Payments**: Solana-based payment system with X402 protocol
- **MCP Support**: Model Context Protocol for AI integration
- **API Key Management**: Secure API key generation and management
- **Multi-language Support**: i18n with English and Russian
- **Wallet Integration**: Solana wallet connection
- **Real-time Updates**: Redis-powered caching
- **Vector Search**: pgvector for semantic search capabilities

## 🛠️ Tech Stack Summary

**Backend:**
- Go 1.25.3
- Fiber (Web Framework)
- Uber FX (Dependency Injection)
- SQLC (Type-safe SQL)
- PostgreSQL + pgvector
- Redis
- JWT Authentication
- Swagger/OpenAPI

**Frontend:**
- Next.js 16 (App Router)
- React 19
- TypeScript 5
- Tailwind CSS 4
- shadcn/ui
- next-intl
- Solana Web3.js
- NextAuth

**Infrastructure:**
- Docker & Docker Compose
- PostgreSQL 18 with pgvector
- Redis 7
- MinIO (S3-compatible storage)

## 📝 Database Migrations

Create new migration:
```bash
cd backend
dbmate new migration_name
```

Apply migrations:
```bash
dbmate up
```

Rollback migrations:
```bash
dbmate down
```

## 🔐 Authentication

The application supports:
- Telegram authentication
- JWT token-based sessions
- API key authentication for external access

## 📖 API Documentation

Swagger documentation is available at `/swagger` endpoint when running the backend server.

To regenerate Swagger docs:
```bash
cd backend
swag init
```

## 👥 Author

Created by @Xusk947 (Aziz)