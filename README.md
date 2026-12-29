# Media Catalog API

A small project to practice REST API concepts.
Track media, ratings, and completion status with Go, Gin, MongoDB Atlas, the official MongoDB Go driver, and godotenv.

## Setup

1. Install Go 1.26.1 or later. In Atlas, allow your IP address and create a database user with read, write, and index creation permissions.
2. Create `.env` next to `go.mod`. Use your Atlas connection string and preferred database name. Keep this file out of Git.

   ```dotenv
   MONGODB_URI="mongodb+srv://<username>:<password>@<cluster-host>/?retryWrites=true&w=majority"
   DATABASE_NAME="<database name>"
   ```

3. Run `go run .` from the project directory.

## Endpoints

In Postman or Insomnia, use `http://localhost:8080` as the base URL. Send POST and PATCH bodies as JSON. Replace `:id` with the ID returned by POST.

| Method | Path | Example input | Success response |
| --- | --- | --- | --- |
| GET | `/ping` | None | `200` · `{"message":"pong"}` |
| POST | `/media` | `{"title":"Dune","medium":"book"}` | `201` · Created entry |
| GET | `/media` | `?medium=book&completed=false` | `200` · `page`, `limit`, and a `data` array of entries |
| GET | `/media/:id` | ID in path | `200` · One entry |
| PATCH | `/media/:id` | `{"rating":9,"completed":true}` | `200` · Updated entry |
| GET | `/media/stats` | None | `200` · Catalog totals and average rating |
| DELETE | `/media/:id` | ID in path | `204` · Empty body |

### Example responses

After creating the book and applying the PATCH above, GET by ID returns the same entry as PATCH.

```json
{
  "id": "665f1234567890abcdef1234",
  "title": "Dune",
  "medium": "book",
  "rating": 9,
  "completed": true,
  "createdat": "2026-06-01T12:00:00Z",
  "updatedat": "2026-06-02T15:30:00Z"
}
```

If this is the only entry, `GET /media/stats` returns the following.

```json
{"total_number_of_media": 1, "total_completed": 1, "avg_rating": 9}
```

Unrated entries omit `rating` and do not affect the average. If nothing is rated, `avg_rating` is `null`.

### Create and update fields

POST requires `title` and `medium`. For PATCH, send at least one field from the table. Omitted fields stay unchanged.

| Field | Accepted values |
| --- | --- |
| `title` | Nonblank string, 1–100 characters. Surrounding whitespace is trimmed. |
| `medium` | `movie`, `show`, `game`, `book`, `anime`, or `manga` |
| `rating` | Integer from 0 to 10 |
| `completed` | `true` or `false` (default) |

### List options

- Filter by `title` (case-insensitive partial match), `medium`, or `completed`.
- Pagination starts at `page=1` with `limit=20` (1–100 entries per page).
- Set `sort_by` to `createdat`, `updatedat`, `rating`, or `title` and `order` to `asc` or `desc`. The default is newest first.

## Common errors

- `400` — Invalid input, malformed ID, or empty PATCH body.
- `404` — No entry exists for the supplied ID.
- `409` — POST duplicates a title in the same medium, ignoring case. PATCH currently returns `500` for the same conflict.
