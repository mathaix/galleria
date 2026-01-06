# Prompt Universe

A web game where designers create constrained prompt templates ("Scenes") that players use to generate images. Players can play freely (unlimited renders) or mint scarce, unique editions from a finite, non-repeating deck.

## Features

- **Scenes**: Designers create prompt templates with slot vocabularies
- **Two Generation Modes**:
  - Text-to-image: Pure text prompts
  - Image-to-image: Transform designer's uploaded images with prompts
- **Play/Render**: Unlimited free image generation
- **Mint/Claim**: Scarce editions with guaranteed uniqueness (no duplicates)
- **Atomic Minting**: Concurrent-safe with PostgreSQL row locking
- **Deterministic Deck**: Reproducible combination generation

## Tech Stack

- **Backend**: Go 1.21+
- **Database**: PostgreSQL (JSONB support required)
- **Storage**: Google Cloud Storage
- **Image Generation**: Replicate API (Flux, Stable Diffusion)
- **Auth**: JWT tokens

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- Google Cloud account (for storage)
- Replicate API account (for image generation)

### Setup

1. **Clone and setup**
```bash
git clone <repo>
cd prompt-universe
cp .env.example .env
```

2. **Configure environment variables**
Edit `.env` with your values:
```env
DATABASE_URL=postgresql://user:password@localhost:5432/prompt_universe
GCP_PROJECT_ID=your-project-id
REPLICATE_API_TOKEN=your-replicate-token
JWT_SECRET=your-jwt-secret
```

3. **Create database**
```bash
createdb prompt_universe
psql prompt_universe < migrations/001_init_schema.sql
```

4. **Install dependencies**
```bash
go mod download
```

5. **Run the server**
```bash
go run cmd/api/main.go
```

Server will start on `http://localhost:8080`

## API Endpoints

### Public Endpoints

- `GET /health` - Health check
- `GET /api/scenes` - List published scenes
- `GET /api/scenes/:id` - Get scene details
- `GET /api/scenes/:id/editions` - Gallery of minted editions
- `GET /api/editions/:id` - Get edition details
- `POST /api/scenes/:id/render` - Generate free render (optional auth)

### Protected Endpoints (require JWT)

- `POST /api/scenes` - Create scene
- `POST /api/scenes/:id/publish` - Publish scene
- `POST /api/scenes/:id/mint` - Mint scarce edition
- `GET /api/me/editions` - List my owned editions

## Example: Create a Scene

```bash
curl -X POST http://localhost:8080/api/scenes \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Rembrandt Transformations",
    "description": "Transform images in various artistic styles",
    "base_image": "https://example.com/your-image.jpg",
    "template": "Redraw this picture in {style} with {3colors}",
    "style_tail": "high quality, detailed",
    "slots": {
      "style": {"count": 1, "max_words": 3},
      "3colors": {"count": 3, "max_words": 1}
    },
    "vocab": {
      "style": ["Rembrandt style", "Van Gogh style", "Picasso style"],
      "3colors": ["red,blue,gold", "green,purple,silver", "black,white,crimson"]
    },
    "supply_total": 9
  }'
```

## Project Structure

```
prompt-universe/
├── cmd/api/              # Application entry point
├── internal/
│   ├── api/              # HTTP handlers and routing
│   │   ├── handlers/     # Request handlers
│   │   └── middleware/   # Auth middleware
│   ├── config/           # Configuration
│   ├── database/         # Database connection
│   ├── models/           # Data models
│   └── services/         # Business logic
│       ├── scene.go      # Scene management
│       ├── edition.go    # Minting and rendering
│       ├── imagegen.go   # Image generation API
│       └── storage.go    # Cloud storage
├── migrations/           # Database migrations
└── go.mod
```

## Database Schema

- **users**: User accounts
- **scenes**: Prompt templates with deck configuration
- **editions**: Minted scarce editions (unique serial per scene)
- **renders**: Optional tracking of non-scarce plays

## Atomic Minting

Minting uses PostgreSQL row-level locking to prevent duplicate serials:

```sql
SELECT ... FROM scenes WHERE scene_id = $1 FOR UPDATE;
-- Check minted_count < supply_total
-- Increment minted_count
-- Insert edition with serial
COMMIT;
```

## Development

### Build

```bash
go build -o prompt-universe cmd/api/main.go
```

### Run tests

```bash
go test ./...
```

### Deploy to GCP VM

```bash
GOOS=linux GOARCH=amd64 go build -o prompt-universe cmd/api/main.go
gcloud compute scp ./prompt-universe vm-instance:~/
```

## MVP Scope

**Included:**
- Scene creation and validation
- Deck precomputation with deterministic shuffle
- Play/render flow (unlimited)
- Mint/claim flow with finite supply
- Gallery views
- Basic JWT auth

**Excluded (Phase 2):**
- Payments, revenue splits, royalties
- Marketplace and transfers
- On-chain minting
- LLM-assisted scene building
- Advanced bot mitigation

## License

MIT
