package course_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aksornproject/aksorn-senior-backend-assessment/internal/course"
)

func TestRecordAttemptRejectsUnknownLesson(t *testing.T) {
	// Invalid input is rejected before storage is accessed.
	service := course.NewService(nil)

	attempt := course.Attempt{
		AttemptID: "example-001",
		LearnerID: "learner-001",
		CourseID:  course.CourseID,
		LessonID:  "missing-lesson",
		Score:     75,
	}
	if err := service.RecordAttempt(
		context.Background(),
		attempt,
	); !errors.Is(
		err,
		course.ErrUnknownLesson,
	) {
		t.Fatalf("RecordAttempt error = %v, want ErrUnknownLesson", err)
	}
}

type fakeAttemptRepo struct {
	attempts []course.Attempt
}

func (f *fakeAttemptRepo) Add(_ context.Context, attempt course.Attempt) error {
	f.attempts = append(f.attempts, attempt)
	return nil
}

func (f *fakeAttemptRepo) List(
	_ context.Context,
	learnerID, courseID string,
) ([]course.Attempt, error) {
	var out []course.Attempt

	for _, a := range f.attempts {
		if a.LearnerID == learnerID && a.CourseID == courseID {
			out = append(out, a)
		}
	}

	return out, nil
}

func lessonByID(t *testing.T, lessons []course.LessonProgress, id string) course.LessonProgress {
	t.Helper()

	for _, l := range lessons {
		if l.LessonID == id {
			return l
		}
	}

	t.Fatalf("lesson %q not found in progress", id)

	return course.LessonProgress{}
}

func assertBestScore(t *testing.T, got *int, want *int) {
	t.Helper()

	if want == nil {
		if got != nil {
			t.Fatalf("best_score = %d, want nil", *got)
		}

		return
	}

	if got == nil {
		t.Fatalf("best_score = nil, want %d", *want)
	}

	if *got != *want {
		t.Fatalf("best_score = %d, want %d", *got, *want)
	}
}

func TestProgressEmptyLearnerReturnsAllLessonsUnattempted(t *testing.T) {
	service := course.NewService(&fakeAttemptRepo{})

	got, err := service.Progress(context.Background(), "learner-empty", course.CourseID)
	if err != nil {
		t.Fatalf("Progress error = %v", err)
	}

	if got.ProgressPercent != 0 || got.Completed {
		t.Fatalf("got progress=%d completed=%v, want 0/false", got.ProgressPercent, got.Completed)
	}

	if len(got.Lessons) != 3 {
		t.Fatalf("len(Lessons) = %d, want 3", len(got.Lessons))
	}

	for _, id := range []string{"introduction", "practice", "challenge"} {
		lp := lessonByID(t, got.Lessons, id)
		assertBestScore(t, lp.BestScore, nil)

		if lp.Passed {
			t.Fatalf("lesson %q passed = true, want false", id)
		}
	}
}

func TestProgressScoreZeroIsNotNull(t *testing.T) {
	repo := &fakeAttemptRepo{}
	service := course.NewService(repo)
	ctx := context.Background()

	err := service.RecordAttempt(ctx, course.Attempt{
		AttemptID: "a-zero",
		LearnerID: "learner-zero",
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     0,
	})
	if err != nil {
		t.Fatalf("RecordAttempt error = %v", err)
	}

	got, err := service.Progress(ctx, "learner-zero", course.CourseID)
	if err != nil {
		t.Fatalf("Progress error = %v", err)
	}

	wantZero := 0
	intro := lessonByID(t, got.Lessons, "introduction")
	assertBestScore(t, intro.BestScore, &wantZero)

	if intro.Passed {
		t.Fatalf("introduction passed = true, want false for score 0")
	}
}

func TestProgressPassingThresholdBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		lessonID string
		score    int
		wantPass bool
	}{
		{name: "introduction below", lessonID: "introduction", score: 59, wantPass: false},
		{name: "introduction exact", lessonID: "introduction", score: 60, wantPass: true},
		{name: "practice below", lessonID: "practice", score: 69, wantPass: false},
		{name: "practice exact", lessonID: "practice", score: 70, wantPass: true},
		{name: "challenge below", lessonID: "challenge", score: 79, wantPass: false},
		{name: "challenge exact", lessonID: "challenge", score: 80, wantPass: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeAttemptRepo{}
			service := course.NewService(repo)
			ctx := context.Background()

			err := service.RecordAttempt(ctx, course.Attempt{
				AttemptID: "att-" + tc.name,
				LearnerID: "learner-1",
				CourseID:  course.CourseID,
				LessonID:  tc.lessonID,
				Score:     tc.score,
			})
			if err != nil {
				t.Fatalf("RecordAttempt error = %v", err)
			}

			got, err := service.Progress(ctx, "learner-1", course.CourseID)
			if err != nil {
				t.Fatalf("Progress error = %v", err)
			}

			lp := lessonByID(t, got.Lessons, tc.lessonID)
			if lp.Passed != tc.wantPass {
				t.Fatalf(
					"%s score %d: passed=%v, want %v",
					tc.lessonID,
					tc.score,
					lp.Passed,
					tc.wantPass,
				)
			}
		})
	}
}

func TestProgressMultipleAttemptsRetainsBestAndPass(t *testing.T) {
	repo := &fakeAttemptRepo{}
	service := course.NewService(repo)
	ctx := context.Background()

	attempts := []course.Attempt{
		{
			AttemptID: "a1",
			LearnerID: "learner-1",
			CourseID:  course.CourseID,
			LessonID:  "introduction",
			Score:     85,
		},
		{
			AttemptID: "a2",
			LearnerID: "learner-1",
			CourseID:  course.CourseID,
			LessonID:  "introduction",
			Score:     40,
		},
		{
			AttemptID: "a3",
			LearnerID: "learner-1",
			CourseID:  course.CourseID,
			LessonID:  "practice",
			Score:     50,
		},
		{
			AttemptID: "a4",
			LearnerID: "learner-1",
			CourseID:  course.CourseID,
			LessonID:  "practice",
			Score:     75,
		},
	}

	for _, a := range attempts {
		if err := service.RecordAttempt(ctx, a); err != nil {
			t.Fatalf("RecordAttempt(%s) error = %v", a.AttemptID, err)
		}
	}

	got, err := service.Progress(ctx, "learner-1", course.CourseID)
	if err != nil {
		t.Fatalf("Progress error = %v", err)
	}

	wantIntro := 85
	intro := lessonByID(t, got.Lessons, "introduction")
	assertBestScore(t, intro.BestScore, &wantIntro)

	if !intro.Passed {
		t.Fatalf("introduction passed = false, want true")
	}

	wantPractice := 75
	practice := lessonByID(t, got.Lessons, "practice")
	assertBestScore(t, practice.BestScore, &wantPractice)

	if !practice.Passed {
		t.Fatalf("practice passed = false, want true")
	}
}

func TestProgressRequiredVsOptionalAndCompletion(t *testing.T) {
	ctx := context.Background()

	t.Run("optional only does not change progress", func(t *testing.T) {
		service := course.NewService(&fakeAttemptRepo{})
		_ = service.RecordAttempt(ctx, course.Attempt{
			AttemptID: "a1",
			LearnerID: "l1",
			CourseID:  course.CourseID,
			LessonID:  "challenge",
			Score:     95,
		})

		got, err := service.Progress(ctx, "l1", course.CourseID)
		if err != nil {
			t.Fatalf("Progress error = %v", err)
		}

		if got.ProgressPercent != 0 || got.Completed {
			t.Fatalf("got %d%% completed=%v, want 0%%/false", got.ProgressPercent, got.Completed)
		}

		challenge := lessonByID(t, got.Lessons, "challenge")
		if !challenge.Passed {
			t.Fatalf("challenge passed = false, want true")
		}
	})

	t.Run("one required passed is 50 percent", func(t *testing.T) {
		service := course.NewService(&fakeAttemptRepo{})
		_ = service.RecordAttempt(ctx, course.Attempt{
			AttemptID: "a1",
			LearnerID: "l1",
			CourseID:  course.CourseID,
			LessonID:  "introduction",
			Score:     60,
		})

		got, err := service.Progress(ctx, "l1", course.CourseID)
		if err != nil {
			t.Fatalf("Progress error = %v", err)
		}

		if got.ProgressPercent != 50 || got.Completed {
			t.Fatalf("got %d%% completed=%v, want 50%%/false", got.ProgressPercent, got.Completed)
		}
	})

	t.Run("both required passed completes course even if optional failed", func(t *testing.T) {
		service := course.NewService(&fakeAttemptRepo{})
		_ = service.RecordAttempt(ctx, course.Attempt{
			AttemptID: "a1",
			LearnerID: "l1",
			CourseID:  course.CourseID,
			LessonID:  "introduction",
			Score:     60,
		})
		_ = service.RecordAttempt(ctx, course.Attempt{
			AttemptID: "a2",
			LearnerID: "l1",
			CourseID:  course.CourseID,
			LessonID:  "practice",
			Score:     70,
		})
		_ = service.RecordAttempt(ctx, course.Attempt{
			AttemptID: "a3",
			LearnerID: "l1",
			CourseID:  course.CourseID,
			LessonID:  "challenge",
			Score:     50,
		})

		got, err := service.Progress(ctx, "l1", course.CourseID)
		if err != nil {
			t.Fatalf("Progress error = %v", err)
		}

		if got.ProgressPercent != 100 || !got.Completed {
			t.Fatalf("got %d%% completed=%v, want 100%%/true", got.ProgressPercent, got.Completed)
		}

		wantChallenge := 50
		challenge := lessonByID(t, got.Lessons, "challenge")
		assertBestScore(t, challenge.BestScore, &wantChallenge)

		if challenge.Passed {
			t.Fatalf("challenge passed = true, want false")
		}
	})
}

func TestProgressLearnerIsolation(t *testing.T) {
	service := course.NewService(&fakeAttemptRepo{})
	ctx := context.Background()

	_ = service.RecordAttempt(ctx, course.Attempt{
		AttemptID: "a1",
		LearnerID: "learner-a",
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     90,
	})
	_ = service.RecordAttempt(ctx, course.Attempt{
		AttemptID: "a2",
		LearnerID: "learner-a",
		CourseID:  course.CourseID,
		LessonID:  "practice",
		Score:     90,
	})
	_ = service.RecordAttempt(ctx, course.Attempt{
		AttemptID: "a3",
		LearnerID: "learner-b",
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     50,
	})

	got, err := service.Progress(ctx, "learner-b", course.CourseID)
	if err != nil {
		t.Fatalf("Progress error = %v", err)
	}

	if got.ProgressPercent != 0 || got.Completed {
		t.Fatalf("got %d%% completed=%v, want 0%%/false", got.ProgressPercent, got.Completed)
	}

	wantIntro := 50
	intro := lessonByID(t, got.Lessons, "introduction")
	assertBestScore(t, intro.BestScore, &wantIntro)

	practice := lessonByID(t, got.Lessons, "practice")
	assertBestScore(t, practice.BestScore, nil)
}

func TestProgressValidation(t *testing.T) {
	service := course.NewService(&fakeAttemptRepo{})
	ctx := context.Background()

	if _, err := service.Progress(ctx, "   ", course.CourseID); !errors.Is(
		err,
		course.ErrInvalidInput,
	) {
		t.Fatalf("blank learner error = %v, want ErrInvalidInput", err)
	}

	if _, err := service.Progress(ctx, "learner-1", "unknown-course"); !errors.Is(
		err,
		course.ErrUnknownCourse,
	) {
		t.Fatalf("unknown course error = %v, want ErrUnknownCourse", err)
	}
}
