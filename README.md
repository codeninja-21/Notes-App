# Private Notes App

A full-stack **private notes** application with authentication, built using **Golang**, **PostgreSQL**, **Next.js**, and **Docker**. Each user can only view, edit, and delete their own notes.

## Features

### Backend (Golang + PostgreSQL + JWT)
- **Authentication**
  - `POST /register` - Register new user
  - `POST /login` - Login and receive JWT token
  
- **Notes API (All require JWT authentication)**
  - `POST /notes` - Create note (requires JWT)
  - `GET /notes` - Get authenticated user's notes only (requires JWT)
  - `GET /notes/{id}` - Get single note by ID (owner only, requires JWT)
  - `DELETE /notes/{id}` - Delete note (owner only, requires JWT)

- **Logging System (Mandatory)**
  - Every request is logged to PostgreSQL `logs` table
  - Logs include:
    - Date & time
    - HTTP method & endpoint
    - Request headers (Authorization masked)
    - Request payload
    - Response body
    - Response status code

### Frontend (Next.js + TypeScript + TailwindCSS)
- User registration and login
- JWT token management (localStorage)
- CRUD operations for notes
- View **only your own notes** (private notes)
- View note details (owner only)
- Delete own notes (owner only)
- **Bonus:** Image URL support for notes
- Modern, responsive UI with TailwindCSS
- Lucide React icons
- Authentication guards on all protected pages

### Deployment (Docker)
- Multi-container Docker setup with `docker-compose`
- Services:
  - **Backend** - Golang API
  - **Frontend** - Next.js app
  - **PostgreSQL** - Database with persistent volume
- Health checks for database
- Container networking
- Volume persistence for database data

## Tech Stack

**Backend:**
- Go 1.21
- PostgreSQL 15
- JWT (golang-jwt/jwt/v5)
- Gorilla Mux (router)
- bcrypt (password hashing)
- CORS support

**Frontend:**
- Next.js 14.1
- React 18
- TypeScript
- TailwindCSS
- Axios (HTTP client)
- Lucide React (icons)

**DevOps:**
- Docker
- Docker Compose

## Prerequisites

- Docker Desktop installed
- Docker Compose installed
- (Optional) Go 1.21+ and Node.js 18+ for local development

## Quick Start with Docker

### 1. Clone and Navigate
```bash
cd notes_sharing_app
```

### 2. Start All Services
```bash
docker-compose up --build
```

This will:
- Build the backend and frontend images
- Start PostgreSQL with persistent volume
- Create database tables automatically
- Start all services

### 3. Access the Application
- **Frontend:** http://localhost:3000
- **Backend API:** http://localhost:8080
- **PostgreSQL:** localhost:5432

### 4. Stop Services
```bash
docker-compose down
```

### 5. Clean Up (Remove Volumes)
```bash
docker-compose down -v
```

## Local Development Setup

### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Copy environment file:
```bash
copy .env.example .env
```

3. Install dependencies:
```bash
go mod download
```

4. Ensure PostgreSQL is running (via Docker or local):
```bash
docker run --name notes_postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=notes_db -p 5432:5432 -d postgres:15-alpine
```

5. Run the backend:
```bash
go run main.go
```

Backend will start on http://localhost:8080

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create environment file:
```bash
copy .env.local.example .env.local
```

Or create `.env.local` with:
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

4. Run development server:
```bash
npm run dev
```

Frontend will start on http://localhost:3000

## API Documentation

### Authentication Endpoints

#### Register
```http
POST /register
Content-Type: application/json

{
  "username": "john",
  "password": "secret123"
}
```

**Response:**
```json
{
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "username": "john",
    "created_at": "2025-10-12T10:00:00Z"
  }
}
```

#### Login
```http
POST /login
Content-Type: application/json

{
  "username": "john",
  "password": "secret123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "john",
    "created_at": "2025-10-12T10:00:00Z"
  }
}
```

### Notes Endpoints

#### Create Note (Protected)
```http
POST /notes
Authorization: Bearer <JWT_TOKEN>
Content-Type: application/json

{
  "title": "My First Note",
  "content": "This is the content of my note",
  "image_url": "https://example.com/image.jpg"
}
```

#### Get All Notes (Protected - Owner Only)
```http
GET /notes
Authorization: Bearer <JWT_TOKEN>
```

**Response (only returns authenticated user's notes):**
```json
[
  {
    "id": 1,
    "user_id": 1,
    "title": "My First Note",
    "content": "This is the content",
    "image_url": "https://example.com/image.jpg",
    "created_at": "2025-10-12T10:00:00Z",
    "updated_at": "2025-10-12T10:00:00Z",
    "username": "john"
  }
]
```

#### Get Note by ID (Protected - Owner Only)
```http
GET /notes/{id}
Authorization: Bearer <JWT_TOKEN>
```

#### Delete Note (Protected - Owner Only)
```http
DELETE /notes/{id}
Authorization: Bearer <JWT_TOKEN>
```

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Notes Table
```sql
CREATE TABLE notes (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Logs Table (Mandatory)
```sql
CREATE TABLE logs (
    id SERIAL PRIMARY KEY,
    datetime TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    method VARCHAR(10) NOT NULL,
    endpoint VARCHAR(255) NOT NULL,
    request_headers TEXT,
    payload TEXT,
    response_body TEXT,
    status_code INTEGER NOT NULL
);
```

## Project Structure

```
notes_sharing_app/
├── backend/
│   ├── database/
│   │   └── database.go          # DB connection & table creation
│   ├── handlers/
│   │   ├── auth.go              # Register & Login handlers
│   │   └── notes.go             # Notes CRUD handlers
│   ├── middleware/
│   │   ├── auth.go              # JWT authentication middleware
│   │   └── logger.go            # Request logging middleware
│   ├── models/
│   │   └── models.go            # Data structures
│   ├── main.go                  # Entry point
│   ├── go.mod                   # Go dependencies
│   ├── Dockerfile               # Backend Docker image
│   ├── .env                     # Environment variables
│   └── .env.example             # Example environment file
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   │   ├── login/           # Login page
│   │   │   ├── register/        # Register page
│   │   │   ├── notes/
│   │   │   │   ├── new/         # Create note page
│   │   │   │   └── [id]/        # Note detail page
│   │   │   ├── page.tsx         # Home page (all notes)
│   │   │   ├── layout.tsx       # Root layout
│   │   │   └── globals.css      # Global styles
│   │   └── lib/
│   │       ├── api.ts           # API client (axios)
│   │       └── auth.ts          # Auth utilities
│   ├── package.json             # npm dependencies
│   ├── tsconfig.json            # TypeScript config
│   ├── tailwind.config.ts       # TailwindCSS config
│   ├── next.config.js           # Next.js config
│   ├── Dockerfile               # Frontend Docker image
│   └── .env.local               # Environment variables
├── docker-compose.yml           # Docker orchestration
├── .gitignore
└── README.md
```

## Environment Variables

### Backend (.env)
```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=notes_db
JWT_SECRET=your-secret-key-change-this-in-production-12345
PORT=8080
```

### Frontend (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Security Features

- **Password Hashing:** bcrypt with default cost
- **JWT Authentication:** HS256 algorithm, 7-day expiration
- **Authorization Middleware:** All notes endpoints require valid JWT
- **Private Notes:** Users can only view, edit, and delete their own notes
- **Owner-only Access:** All note operations are restricted to the note owner
- **Masked Logging:** Authorization headers are masked in logs
- **CORS:** Configured for frontend access
- **Frontend Guards:** Redirects to login if not authenticated

## Testing the Application

### 1. Register a New User
- Navigate to http://localhost:3000/register
- Create an account

### 2. Login
- Go to http://localhost:3000/login
- Login with your credentials

### 3. Create Notes
- Click "New Note" button
- Fill in title, content, and optional image URL
- Submit the form

### 4. View Your Notes
- Only your own notes are displayed on the home page
- Other users cannot see your notes
- Click "View" to see note details

### 5. Delete Your Notes
- You can only delete your own notes
- Other users cannot access or delete your notes
- Click the delete button on your notes

### 6. Check Logs
Connect to PostgreSQL and query logs:
```bash
docker exec -it notes_postgres psql -U postgres -d notes_db
```

```sql
SELECT * FROM logs ORDER BY datetime DESC LIMIT 10;
```

## Troubleshooting

### Backend fails to start
- Ensure PostgreSQL is healthy: `docker-compose ps`
- Check backend logs: `docker-compose logs backend`

### Frontend can't connect to backend
- Verify backend is running on port 8080
- Check CORS configuration in backend
- Ensure `NEXT_PUBLIC_API_URL` is set correctly

### Database connection issues
- Wait for PostgreSQL health check to pass
- Check PostgreSQL logs: `docker-compose logs postgres`

### Port conflicts
If ports are already in use, modify `docker-compose.yml`:
```yaml
services:
  frontend:
    ports:
      - "3001:3000"  # Change host port
```

## Future Enhancements

- [ ] Image upload to storage service (S3, Cloudinary)
- [ ] Rich text editor for note content
- [ ] Note categories/tags
- [ ] Search and filter functionality
- [ ] User profile management
- [ ] Email verification
- [ ] Password reset
- [ ] Note editing functionality
- [ ] Optional note sharing with specific users
- [ ] Export notes as PDF/Markdown

## License

MIT License - Feel free to use this project for learning and development.

## Author

Created for PKL project - Notes Sharing Application

---

**Happy Coding!** 🚀
