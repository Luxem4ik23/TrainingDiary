# Database design

The migration `migrations/001_init.sql` creates five related tables.

| Table | Main columns | Relation |
|---|---|---|
| `users` | `id`, `email`, `password_hash`, `created_at` | One user owns many workouts and exercises |
| `exercises` | `id`, `user_id`, `name`, `muscle_group`, `is_archived` | User-owned exercise catalog |
| `workouts` | `id`, `user_id`, `started_at`, `duration_minutes`, `notes` | Belongs to one user |
| `workout_exercises` | `id`, `workout_id`, `exercise_id`, `position` | Resolves the many-to-many workout/exercise relation |
| `sets` | `id`, `workout_exercise_id`, `set_number`, `repetitions`, `weight_kg` | Each set belongs to one exercise entry in one workout |

All primary identifiers are UUIDs. Foreign keys preserve the relations: deleting a user removes their data; deleting a workout removes its exercise entries and sets; an exercise with history is archived instead of physically deleted. Database constraints reject blank exercise names, invalid positions, non-positive repetitions and negative weights. Indexes support lookups by user/date and ordered workout contents.

## Relationship sketch

```text
users 1 ─── * workouts 1 ─── * workout_exercises * ─── 1 exercises
                                      |
                                      1
                                      |
                                      * sets
```
