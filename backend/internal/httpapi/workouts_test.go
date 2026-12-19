package httpapi

import (
	"testing"
)

func TestValidateWorkoutAcceptsValidInput(t *testing.T) {
	input := workoutInput{
		StartedAt:       "2026-11-07T16:30:00+03:00",
		DurationMinutes: 45,
		Exercises: []workoutExerciseInput{{
			ExerciseID: "00000000-0000-4000-8000-000000000001",
			Sets:       []setInput{{Repetitions: 10, WeightKG: 42.5}},
		}},
	}
	if _, err := validateWorkout(input); err != nil {
		t.Fatalf("validateWorkout() error = %v", err)
	}
	if input.Exercises[0].Position != 1 {
		t.Fatalf("default position = %d, want 1", input.Exercises[0].Position)
	}
}

func TestValidateWorkoutRejectsInvalidSets(t *testing.T) {
	input := workoutInput{
		StartedAt: "2026-11-07T16:30:00Z",
		Exercises: []workoutExerciseInput{{
			ExerciseID: "00000000-0000-4000-8000-000000000001",
			Sets:       []setInput{{Repetitions: 0, WeightKG: -1}},
		}},
	}
	if _, err := validateWorkout(input); err == nil {
		t.Fatal("validateWorkout() accepted invalid set values")
	}
}
