## Running the Service

```bash
go run main.go
```

The server will start on `http://localhost:8080`. You should see:
```
Server starting on port :8080
```

Keep this terminal window open while testing.

## Testing with curl

### 1. Create an Event

**Request:**
```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Example Taller",
    "description": "Events Description",
    "start_time": "2026-01-02T09:00:00Z",
    "end_time": "2026-01-02T17:00:00Z"
  }'
```

**Expected Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Example Taller",
  "description": "Events Description",
  "start_time": "2026-01-02T09:00:00Z",
  "end_time": "2026-01-02T17:00:00Z",
  "created_at": "2026-01-02T15:30:00Z"
}
```

**Save the `id` from the response** - you'll need it for the next steps.

### 2. Create Another Event (for testing list endpoint)

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Example Taller",
    "description": "Events Description",
    "start_time": "2026-01-02T14:00:00Z",
    "end_time": "2026-01-02T18:00:00Z"
  }'
```

### 3. List All Events

**Request:**
```bash
curl http://localhost:8080/events
```

**Expected Response (200 OK):**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Example Taller",
    "description": "Events Description",
    "start_time": "2026-01-02T14:00:00Z",
    "end_time": "2026-01-02T18:00:00Z",
    "created_at": "2026-01-02T15:30:00Z"
  },
  {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "title": "Example Taller",
    "description": "Events Description",
    "start_time": "2026-01-02T09:00:00Z",
    "end_time": "2026-01-02T17:00:00Z",
    "created_at": "2026-01-02T15:31:00Z"
  }
]
```

Note: Events are ordered by `start_time` in ascending order.

### 4. Get Event by ID

Replace `{event-id}` with the UUID from step 1:

**Request:**
```bash
curl http://localhost:8080/events/{event-id}
```

**Example:**
```bash
curl http://localhost:8080/events/550e8400-e29b-41d4-a716-446655440000
```

**Expected Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Example Taller",
  "description": "Events Description",
  "start_time": "2026-01-02T09:00:00Z",
  "end_time": "2026-01-02T17:00:00Z",
  "created_at": "2026-01-02T15:30:00Z"
}
```
