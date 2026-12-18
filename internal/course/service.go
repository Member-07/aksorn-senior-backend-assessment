package course

import (
	"context"
	"strings"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) RecordAttempt(ctx context.Context, attempt Attempt) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := ValidateAttempt(attempt); err != nil {
		return err
	}

	// still can duplicate attempt_id, learner_id, course_id and lesson_id
	// fix in technical note
	if err := s.repo.Add(ctx, attempt); err != nil {
		return err
	}

	return nil
}

func (s *Service) Progress(ctx context.Context, learnerID, courseID string) (Progress, error) {
	if err := ctx.Err(); err != nil {
		return Progress{}, err
	}

	if strings.TrimSpace(learnerID) == "" {
		return Progress{}, ErrInvalidInput
	}

	if courseID != CourseID {
		return Progress{}, ErrUnknownCourse
	}

	attempts, err := s.repo.List(ctx, learnerID, courseID)
	if err != nil {
		return Progress{}, err
	}

	bestByLesson := make(map[string]int)
	for _, attempt := range attempts {
		prev, ok := bestByLesson[attempt.LessonID]
		if !ok || attempt.Score > prev {
			bestByLesson[attempt.LessonID] = attempt.Score
		}
	}

	fixed := FixedCourse()
	lessons := make([]LessonProgress, 0, len(fixed.Lessons))
	requiredTotal := 0
	requiredPassed := 0

	for _, lesson := range fixed.Lessons {
		lp := LessonProgress{LessonID: lesson.ID}
		if best, ok := bestByLesson[lesson.ID]; ok {
			score := best
			lp.BestScore = &score
			lp.Passed = best >= lesson.PassingScore
		}

		if lesson.Required {
			requiredTotal++
			if lp.Passed {
				requiredPassed++
			}
		}

		lessons = append(lessons, lp)
	}

	progressPercent := 0
	if requiredTotal > 0 {
		progressPercent = (requiredPassed * 100) / requiredTotal
	}

	return Progress{
		LearnerID:       learnerID,
		CourseID:        courseID,
		Lessons:         lessons,
		ProgressPercent: progressPercent,
		Completed:       requiredTotal > 0 && requiredPassed == requiredTotal,
	}, nil
}
