# Training Diary API

Base URL for local development: `http://localhost:8080`. Requests and responses use JSON. Protected routes require `Authorization: Bearer <accessToken>`.

## Routes

| Method | Path | Authentication | Result |
|---|---|---|---|
| GET | `/health` | No | API and PostgreSQL availability |
| POST | `/auth/register` | No | Create account and issue JWT |
| POST | `/auth/login` | No | Verify credentials and issue JWT |
| GET | `/me` | Yes | Current account |
| GET, POST | `/exercises` | Yes | List or create exercise |
| GET, PATCH, DELETE | `/exercises/{id}` | Yes | Read, update or archive exercise |
| GET, POST | `/workouts` | Yes | List or create workout |
| GET, PUT, DELETE | `/workouts/{id}` | Yes | Read, replace or delete workout |

## Registration

`POST /auth/register`

```json
{"email":"student@example.org","password":"strong-password-123"}
```

Passwords must be 8–72 bytes and are stored as bcrypt hashes. A successful response contains `accessToken`, `tokenType`, `expiresIn` and the user record. Email addresses are normalized to lowercase.

## Exercise

`POST /exercises`

```json
{"name":"Bench press","muscleGroup":"chest"}
```

`PATCH /exercises/{id}` accepts `name`, `muscleGroup` or both. `DELETE` archives an exercise so existing workout history remains readable.

## Workout and sets

`POST /workouts` and `PUT /workouts/{id}` use an RFC3339 timestamp. PUT replaces the workout's nested exercises and sets in a single transaction.

```json
{
  "startedAt":"2026-11-07T16:30:00+03:00",
  "durationMinutes":55,
  "notes":"Upper body",
  "exercises":[
    {"exerciseId":"00000000-0000-4000-8000-000000000001","position":1,
     "sets":[{"repetitions":10,"weightKg":40},{"repetitions":8,"weightKg":45}]}
  ]
}
```

Every exercise referenced by a workout must belong to the authenticated user. The API validates set repetitions and weight and commits the workout together with all nested rows, or rolls back the entire change. `DELETE /workouts/{id}` removes the workout and its nested rows through foreign-key cascades.
