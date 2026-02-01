# Voting Demo - AI Agent Instructions

## Project Overview

A minimal full-stack voting system for learning modern web development:
- **Backend**: Go with Gin framework + SQLite (GORM ORM)
- **Frontend**: Vue 3 + TypeScript + Vite with TDesign components
- **Deployment**: Docker Compose (single-command launch)
- **Architecture**: Simple REST API with frontend proxying to backend

## Architecture & Key Components

### Backend (`backend/main.go`)
- **Framework**: Gin (lightweight HTTP framework)
- **Database**: SQLite with GORM ORM
- **Data Models**: `Poll` (title + timestamp) and `PollOption` (content + vote_count)
- **API Response Format**: Unified `Response{Code, Message, Data}` struct
- **CORS**: Enabled for all origins (development setting)
- **Database Path**: `/app/data/voting.db` (persisted via Docker volume)

### Frontend (`frontend/src/`)
- **Entry**: `App.vue` - single page with modal-based UI (create poll / vote modals)
- **API Client**: `api.ts` - Axios with baseURL `/api`, timeout 5s
- **Build**: `vite build` produces optimized static files
- **Dev Server**: Vite dev server proxies `/api/*` to `http://localhost:8080`
- **UI Library**: TDesign Vue (t-button, t-form, t-message) for consistent UI

### Data Flow
1. Frontend makes HTTP requests to `/api/polls*` endpoints
2. Vite dev server proxies to backend (8080) | Production Nginx routes to backend
3. Backend queries SQLite, returns unified response format
4. Frontend displays results via TDesign components

## Critical Developer Workflows

### Local Development
```bash
# Option A: Docker (recommended for complete setup)
docker-compose up --build  # Starts backend:8080 + frontend:80 + persistent data volume

# Option B: Manual development
# Terminal 1: Backend
cd backend && go run main.go  # Listens on :8080

# Terminal 2: Frontend  
cd frontend && npm install && npm run dev  # Vite dev server on :5173
# Access via http://localhost:5173 (proxies /api to :8080)
```

### Build Steps
- **Backend**: `go build` (requires CGO_ENABLED=1 for SQLite), produces binary
- **Frontend**: `npm run build` → outputs `dist/` directory for Nginx
- **Docker**: Multi-stage build (Go builder → Alpine runtime) in `backend/Dockerfile`

### Database Management
- Auto-migration via GORM (`db.AutoMigrate(&Poll{}, &PollOption{})`)
- No manual schema setup required
- Data persists in `./data/voting.db` (Docker volume mapping)

## Project-Specific Conventions

### API Response Contract
**All endpoints return this structure:**
```json
{
  "code": 0,           // 0 = success, non-zero = error code
  "message": "ok",     // Human-readable message (often Chinese)
  "data": {}          // Response payload (null for delete operations)
}
```

### Request Validation
- Go struct binding with `binding:"required"` tags (auto-parses JSON)
- Frontend validates before sending (e.g., poll title not empty, 2+ options)
- Backend performs defensive checks (poll exists, option belongs to poll)

### Vue 3 Patterns
- **Composition API** with `<script setup>` (not Options API)
- **State Management**: Local `ref()` variables (no Vuex/Pinia)
- **Error Handling**: `MessagePlugin.error()` / `.warning()` / `.success()` toasts
- **Lifecycle**: `onMounted()` to fetch data on component load

## Integration Points & External Dependencies

### Backend Dependencies (`go.mod`)
- `github.com/gin-gonic/gin` - HTTP routing
- `github.com/gin-contrib/cors` - CORS middleware
- `gorm.io` - ORM (database abstraction)
- `gorm.io/driver/sqlite` - SQLite dialect

### Frontend Dependencies (`package.json`)
- `axios` - HTTP client (used in `api.ts`)
- `tdesign-vue-next` - UI component library
- `vue` / `typescript` - Core frameworks
- `vite` - Build tool & dev server

### Docker Configuration
- **Backend Container**: Maps port 8080, volume `/app/data` for SQLite persistence
- **Frontend Container**: Maps port 80 (Nginx serves dist/), depends on backend service
- **Network**: Internal bridge network `voting-network` for service discovery

## Common Agent Tasks & Patterns

### Adding a New API Endpoint
1. **Backend**: Add handler function in `main.go` (e.g., `func updatePoll()`)
2. **Response**: Use `Response{Code: 0, Message: "...", Data: result}`
3. **Frontend**: Add method in `api.ts` with `axios` call
4. **Component**: Call API method, handle `res.data.code === 0` response

### Modifying Data Models
1. Update struct in `backend/main.go` (e.g., add field to `Poll`)
2. Add tags: `json:"fieldName" gorm:"columnName"` for serialization
3. GORM auto-migrates on startup (no manual migration scripts)

### Debugging Tips
- **Backend logs**: Check stdout for Go error messages and SQL queries
- **Frontend network**: Browser DevTools → Network tab to inspect API calls
- **Database**: Connect via SQLite client to `/app/data/voting.db` for inspection
- **CORS issues**: Check backend CORS middleware allows origin/methods

## File Structure Reference

```
backend/
  main.go          # All backend logic (models, handlers, routes, DB init)
  Dockerfile       # Multi-stage Go build
  go.mod           # Dependencies

frontend/
  src/
    App.vue        # Main component (UI layout, modals, state)
    api.ts         # Axios client + TypeScript interfaces
    main.ts        # Vue app initialization
    style.css      # Global styles
  vite.config.ts   # Dev server proxy configuration
  package.json     # Build scripts & dependencies

docker-compose.yml # Service orchestration (backend, frontend, networking)
data/              # SQLite database (persistent volume, git-ignored)
```

## Notes for AI Agents
- **Keep it simple**: This is a learning project—prefer straightforward solutions over architectural patterns
- **Response format matters**: Every backend endpoint must return the `Response` struct
- **Frontend-backend contracts**: API signatures in `api.ts` should match backend handler signatures
- **Testing approach**: Manual UI testing via Docker or dev server (no test suites in place)
- **Avoid over-engineering**: No authentication, no validation beyond MVP requirements
