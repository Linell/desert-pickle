# Personal Knowledge Graph System

A personal knowledge management system that builds an intelligent graph from Apple Notes (and future data sources), enabling natural language interaction with your information.

**Primary User**: Non-technical users (spouse, family) who want to chat with their notes and see connections.

**Core Experience**: A menu bar Electron app where you ask "What did I write about the kitchen renovation?" and get intelligent, context-aware answers.

---

## Non-Goals

- Multi-user or shared knowledge graphs
- Web or mobile access (v1)
- Real-time sync (polling is fine)
- Production-grade security (local tool on trusted machines)
- Offline chat (LLM requires network)

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Electron App                                │
│                                                                     │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                    Renderer (React)                          │   │
│  │   Chat UI ←──── tRPC client ────→ localhost:3001            │   │
│  │   Graph View, Entity Browser                                 │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                              │                                      │
│                         IPC (minimal)                               │
│                              │                                      │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                    Main Process                              │   │
│  │   • Window management, system tray                           │   │
│  │   • Process spawning + health monitoring                     │   │
│  │                                                              │   │
│  │   spawns:                                                    │   │
│  │   ├── Go daemon (desert-pickle-daemon)                      │   │
│  │   ├── API server (Node.js)                                  │   │
│  │   └── Inngest dev server                                     │   │
│  └─────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                     API Server (localhost:3001)                     │
│                                                                     │
│   tRPC Router          Inngest Client         libSQL               │
│   (entities, chat,     (tagger, embedder,     (knowledge.db,       │
│    graph, tags)         extractor)             notes.db readonly)  │
│                                                                     │
│   LLM Client: OpenAI (chat, embeddings) → future: Ollama           │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                     Go Daemon (desert-pickle-daemon)                │
│   • Owns sync timer (not Inngest cron - too slow, clutters logs)   │
│   • Syncs Apple Notes → notes.db via AppleScript                   │
│   • Emits Inngest events on changes                                │
│   • Handles write operations                                        │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                     Inngest Dev Server (localhost:8288)             │
│   • Routes events, provides observability dashboard                │
│   • Switch to Cloud via ENV vars when needed                       │
└─────────────────────────────────────────────────────────────────────┘
```

### Hub-and-Spoke Data Model

```
                    ┌─────────────────────────────────────────┐
                    │         Knowledge Graph Service         │
                    │                                         │
                    │   • Consumes events from all sources    │
                    │   • Builds unified graph                │
                    │   • Tags, links, embeddings             │
                    │   • RAG / LLM orchestration             │
                    │                                         │
                    │   knowledge.db                          │
                    └─────────────────┬───────────────────────┘
                                      │
                         subscribes to Inngest events
                                      │
        ┌─────────────────────────────┼─────────────────────────────┐
        │                             │                             │
        ▼                             ▼                             ▼
┌───────────────────┐   ┌───────────────────┐   ┌───────────────────┐
│  Apple Notes      │   │  Calendar         │   │  Future Sources   │
│  Daemon (Go)      │   │  Daemon (future)  │   │  (Reminders, etc.)│
│                   │   │                   │   │                   │
│  notes.db         │   │  calendar.db      │   │  source.db        │
│  Emits: notes/*   │   │  Emits: calendar/*│   │  Emits: source/*  │
└───────────────────┘   └───────────────────┘   └───────────────────┘
        │                             │                             │
        ▼                             ▼                             ▼
   Apple Notes               macOS Calendar                    Source App
```

Each daemon mirrors its source app exactly. The app itself remains the source of truth.

### Design Principles

1. **Each daemon owns its sync and database** - Go daemon owns `notes.db`. Future calendar daemon owns `calendar.db`. They don't know about each other.

2. **Knowledge Graph is the aggregation layer** - Subscribes to events from all sources, stores references (not copies), adds enrichments.

3. **Inngest is the event bus** - All daemons emit events. Knowledge Graph registers handlers. Adding a new source = new daemon + new event handlers.

4. **Source databases are mirrors, Knowledge Graph is enrichment** - Source DBs reflect external apps exactly. Knowledge Graph adds intelligence.

5. **Separate processes for isolation** - API server runs as separate Node.js process. Inngest functions can run for seconds (LLM calls); embedding in Electron's main process would block IPC. Also enables independent testing, debugging, and hot reload.

6. **TypeScript for Knowledge Graph** - LLM ecosystem (Vercel AI SDK, LangChain) is richest in TypeScript. Inngest-js has full typing.

7. **tRPC for API** - End-to-end type safety without code generation.

---

## Data Model

### Database Separation

```
~/.local/share/notes-app/
├── notes.db              # Go daemon: notes, folders, attachments
├── calendar.db           # Future: events, calendars
└── knowledge.db          # TypeScript: entities, links, tags, embeddings, conversations, settings
```

### Schema Migrations

Each service owns and migrates its own database on startup:

- **Go daemon**: Runs migrations on `notes.db` at startup (goose or embedded SQL)
- **API server**: Runs Drizzle migrations on `knowledge.db` at startup

**Cross-database compatibility**: The knowledge graph only stores `(source_id, source_db)` references—it doesn't depend on source DB internals. Each database maintains a `schema_version` in a `_meta` table.

**Startup sequence** (orchestrated by Electron):
1. Start Go daemon, wait for ready signal (migrations complete)
2. Start API server, which checks `notes.db` version >= minimum required
3. If incompatible: fail with "Please update notes daemon"

**Contract**: `notes.id` is a stable UUID. Breaking changes to notes.db require bumping the minimum version check in the API server.

### Knowledge Graph Tables

**entities** - Nodes in the graph. Two types:
- *Source-backed*: References to notes.db/calendar.db items (kind: `note`, `event`)
- *Derived*: Extracted from content (kind: `person`, `project`, `place`, `concept`)

Key fields: `id`, `kind`, `source_id`, `source_db`, `name`, `description`, `metadata` (JSON)

A special "Self" entity (id: `self`, kind: `person`) represents the user for personal relationships.

**entity_aliases** - Name variants only (nicknames, abbreviations, former names). Each alias resolves to exactly one entity. Relationship terms like "wife" are NOT aliases—they're links.

**links** - Edges connecting entities. Types include:
- Content: `mentions`, `references`, `belongs_to`, `related` (semantic similarity)
- Personal (from Self): `spouse`, `parent`, `child`, `sibling`, `friend`, `coworker`, `boss`
- Inter-entity: `knows`, `works_with`, `part_of`

Each link tracks: `source` (auto/manual), `context` (text snippet where detected)

**tags** - Applied to any entity. Can be auto-generated or manual. Stored normalized (lowercase).

**embeddings** - Vector embeddings for semantic search. Uses libSQL's built-in vector support. Model: `text-embedding-3-small` (1536 dims).

**conversations** - Chat sessions with rolling summaries. Fields: `id`, `title`, `created_at`, `summary`, `summary_embedding_id`, `summary_updated_at`. Summaries are generated every N messages (configurable, default 5) and on conversation close/timeout. Summaries are embedded for semantic search across conversation history.

**messages** - Individual chat messages. Fields: `id`, `conversation_id`, `role` (user/assistant), `content`, `entities_used` (JSON array of entity IDs used for context), `created_at`.

Summarization serves dual purposes:
1. **Searchable history** - "What did we decide about cabinet colors?" retrieves relevant conversation summaries
2. **Relationship extraction** - Summaries explicitly capture relationship statements ("John is user's brother-in-law"), which are parsed and sent to review queue

**processing_state** - Tracks what's been processed (by which processor, content hash) to avoid redundant work.

**review_queue** - Items needing human review: merge suggestions, uncertain entity extractions, relationship suggestions from conversations.

**settings** - User preferences stored as JSON. Schema:
```json
{
  "llm": {
    "model": "gpt-4o",
    "systemPromptAddition": "",
    "temperature": 0.7
  },
  "conversations": {
    "summaryInterval": 5
  }
}
```

---

## Entity Resolution

When the LLM extracts mentions from content, it makes categorical decisions—not confidence scores.

**Resolution flow:**
1. **Exact alias match** → Check entity_aliases table
2. **Relationship term** → Map "wife"→spouse, "mom"→parent, etc. Query links from Self entity
3. **Exact entity name match** → Direct lookup
4. **LLM-assisted matching** → For ambiguous cases, ask the LLM with candidate entities and context

**LLM matching prompt pattern:**
```
Given mention "{mention}" in context "{surrounding text}",
and these candidate entities: [list with descriptions],
does this refer to an existing entity?

Response: { match: "entity_id" | "new" | "uncertain", reasoning: "..." }
```

- `match: entity_id` → Create link
- `match: "new"` → Create entity, add to review queue for potential merge detection
- `match: "uncertain"` → Add to review queue for human decision

Relationship terms (wife→spouse, mom→parent, boss→boss, etc.) resolve via links from the Self entity.

---

## Event System

### Events

**From Go daemon:**
- `notes/note.created` - note_id, title, folder_id, folder_name, timestamps
- `notes/note.updated` - same + content_hash
- `notes/note.deleted` - note_id
- `notes/attachment.added` - attachment_id, note_id, filename, content_type

**Internal (Knowledge Graph):**
- `knowledge/entity.created` - entity_id, kind, name, source_db
- `knowledge/review.needed` - review_id, review_type

**Chat:**
- `chat/conversation.summarize` - conversation_id, message_count (triggered every N messages or on close/timeout)

### Processing Pipeline

```
notes/note.created or notes/note.updated
    │
    ├──► upsert-note-entity     → Create/update entity
    ├──► auto-tag-note          → LLM extracts tags
    ├──► embed-note             → Generate embedding
    ├──► extract-entities       → LLM extracts people/projects/places, creates links
    └──► find-related-notes     → Embedding similarity → 'related' links

chat/conversation.summarize
    │
    ├──► summarize-conversation → LLM generates summary with embedded relationship statements
    ├──► embed-conversation     → Embed summary for semantic search
    └──► extract-relationships  → Parse summary for "[Name] is user's [relationship]" → review queue
```

### Backfill Strategy

Initial sync with thousands of notes uses Inngest concurrency limits to throttle processing. Cancel manually via dev server dashboard if needed.

---

## Services

### Apple Notes Daemon (Go)

Location: `apps/daemon/`

- Syncs Apple Notes to `notes.db` via AppleScript
- **Owns its own sync timer** (not Inngest cron)
- Detects changes via content hashing
- Emits Inngest events on changes
- Handles write operations

### Knowledge Graph Service (TypeScript)

Location: `apps/api/`

Runs on `localhost:3001`, spawned by Electron.

- Registers Inngest functions for all event types
- Manages `knowledge.db`
- LLM integration (OpenAI → future: Ollama)
- tRPC API for Electron
- RAG implementation

**tRPC Routers:**
- `entities` - get, list, search, addAlias, addRelationship
- `chat` - send, history, conversations, closeConversation
- `graph` - neighborhood, fullGraph
- `tags` - list, create, apply
- `review` - list, accept, reject, skip
- `settings` - get, update

### Electron App

Location: `apps/electron/`

- Menu bar presence, main window
- Spawns and manages: Go daemon, API server, Inngest dev server
- Health monitoring, auto-restart on crash
- Minimal IPC (most communication via tRPC)

---

## User Interface

Three-panel layout: sidebar navigation, main content, contextual right panel.

**Views:**
- **Chat** - Conversational interface. Shows which notes/entities provided context. Can scope to folder, tag, or entity.
- **Graph** - Visual entity relationships via React Flow. Filter by type, time, tags.
- **Entity Detail** - Info, aliases, relationships, linked notes. Manual editing.
- **Review Queue** - Merge suggestions, new entity confirmations. Accept/Reject/Skip.

---

## RAG

When a user asks a question, context retrieval:

1. If scoped (folder/tag/entity), prioritize that scope
2. Semantic search via embeddings
3. Time-based retrieval (parses "yesterday", "last week", "3 days ago")
4. If viewing a note, include linked entities
5. Entity resolution for mentioned names → get notes mentioning resolved entities
6. Dedupe, rank, build context window

---

## Project Structure

```
notes-app/
├── apps/
│   ├── daemon/       # Go - Apple Notes sync, AppleScript, event emission
│   ├── api/          # TypeScript - Knowledge Graph, tRPC, Inngest handlers, RAG
│   └── electron/     # Desktop app - process management, React UI
├── packages/
│   ├── ui/           # Shared React components
│   └── shared/       # Shared types & utilities
└── [pnpm workspace + turborepo config]
```

---

## Tech Stack

| Component | Technology |
|-----------|------------|
| Notes Sync | Go, AppleScript |
| Knowledge Graph | TypeScript, Drizzle ORM |
| API | tRPC |
| Event Bus | Inngest |
| Databases | libSQL (notes.db, knowledge.db) |
| Vector Search | libSQL built-in |
| LLM | OpenAI (GPT-4o, text-embedding-3-small) |
| Desktop | Electron |
| UI | React |
| Graph Viz | React Flow |
| Build | Turborepo, pnpm workspaces |
| Validation | Zod |

---

## Adding a New Data Source

1. Create daemon (e.g., `apps/calendar-daemon/`) that syncs to its own DB
2. Define events (`calendar/event.created`, etc.)
3. Add Inngest handlers in API to process events → create entities
4. Update Electron to spawn new daemon
5. Optionally add UI views
