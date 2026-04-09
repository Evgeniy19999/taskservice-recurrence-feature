package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const (
	dailyOccurrencesLimit   = 10
	monthlyOccurrencesLimit = 6
	parityOccurrencesLimit  = 10
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	if normalized.Recurrence.Type == taskdomain.RecurrenceNone {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: normalized.ScheduledAt,
			Recurrence: taskdomain.Recurrence{
				Type: taskdomain.RecurrenceNone,
			},
			IsTemplate: false,
			CreatedAt:  now,
			UpdatedAt:  now,
		}

		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}

		return created, nil
	}

	template := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		Recurrence: taskdomain.Recurrence{
			Type:          normalized.Recurrence.Type,
			IntervalDays:  normalized.Recurrence.IntervalDays,
			DayOfMonth:    normalized.Recurrence.DayOfMonth,
			Parity:        normalized.Recurrence.Parity,
			SpecificDates: normalized.Recurrence.SpecificDates,
		},
		IsTemplate: true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	createdTemplate, err := s.repo.Create(ctx, template)
	if err != nil {
		return nil, err
	}

	occurrences, err := generateOccurrences(normalized)
	if err != nil {
		return nil, err
	}

	var firstCreated *taskdomain.Task
	for _, occurrence := range occurrences {
		parentID := createdTemplate.ID

		instance := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: timePtr(occurrence),
			Recurrence: taskdomain.Recurrence{
				Type: taskdomain.RecurrenceNone,
			},
			IsTemplate:   false,
			ParentTaskID: &parentID,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		createdInstance, err := s.repo.Create(ctx, instance)
		if err != nil {
			return nil, err
		}

		if firstCreated == nil {
			firstCreated = createdInstance
		}
	}

	if firstCreated != nil {
		return firstCreated, nil
	}

	return createdTemplate, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		Recurrence: taskdomain.Recurrence{
			Type:          normalized.Recurrence.Type,
			IntervalDays:  normalized.Recurrence.IntervalDays,
			DayOfMonth:    normalized.Recurrence.DayOfMonth,
			Parity:        normalized.Recurrence.Parity,
			SpecificDates: normalized.Recurrence.SpecificDates,
		},
		UpdatedAt: s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := normalizeRecurrenceInput(input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = recurrence

	if requiresScheduledAt(input.Recurrence.Type) && input.ScheduledAt == nil {
		return CreateInput{}, fmt.Errorf("%w: scheduled_at is required for selected recurrence type", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := normalizeRecurrenceInput(input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = recurrence

	if requiresScheduledAt(input.Recurrence.Type) && input.ScheduledAt == nil {
		return UpdateInput{}, fmt.Errorf("%w: scheduled_at is required for selected recurrence type", ErrInvalidInput)
	}

	return input, nil
}

func normalizeRecurrenceInput(input RecurrenceInput) (RecurrenceInput, error) {
	if input.Type == "" {
		input.Type = taskdomain.RecurrenceNone
	}

	if !input.Type.Valid() {
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch input.Type {
	case taskdomain.RecurrenceNone:
		return RecurrenceInput{
			Type: taskdomain.RecurrenceNone,
		}, nil

	case taskdomain.RecurrenceDaily:
		if input.IntervalDays == nil {
			return RecurrenceInput{}, fmt.Errorf("%w: interval_days is required for daily recurrence", ErrInvalidInput)
		}
		if *input.IntervalDays <= 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: interval_days must be greater than 0", ErrInvalidInput)
		}

		return RecurrenceInput{
			Type:         taskdomain.RecurrenceDaily,
			IntervalDays: input.IntervalDays,
		}, nil

	case taskdomain.RecurrenceMonthly:
		if input.DayOfMonth == nil {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month is required for monthly recurrence", ErrInvalidInput)
		}
		if *input.DayOfMonth < 1 || *input.DayOfMonth > 30 {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}

		return RecurrenceInput{
			Type:       taskdomain.RecurrenceMonthly,
			DayOfMonth: input.DayOfMonth,
		}, nil

	case taskdomain.RecurrenceSpecificDates:
		if len(input.SpecificDates) == 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}

		dates := uniqueSortedTimes(input.SpecificDates)

		return RecurrenceInput{
			Type:          taskdomain.RecurrenceSpecificDates,
			SpecificDates: dates,
		}, nil

	case taskdomain.RecurrenceParity:
		if input.Parity == nil {
			return RecurrenceInput{}, fmt.Errorf("%w: parity is required for parity recurrence", ErrInvalidInput)
		}
		if !input.Parity.Valid() {
			return RecurrenceInput{}, fmt.Errorf("%w: invalid parity value", ErrInvalidInput)
		}

		return RecurrenceInput{
			Type:   taskdomain.RecurrenceParity,
			Parity: input.Parity,
		}, nil

	default:
		return RecurrenceInput{}, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}
}

func requiresScheduledAt(recurrenceType taskdomain.RecurrenceType) bool {
	switch recurrenceType {
	case taskdomain.RecurrenceDaily, taskdomain.RecurrenceMonthly, taskdomain.RecurrenceParity:
		return true
	default:
		return false
	}
}

func uniqueSortedTimes(values []time.Time) []time.Time {
	if len(values) == 0 {
		return nil
	}

	unique := make(map[string]time.Time, len(values))
	for _, value := range values {
		normalized := value.UTC()
		unique[normalized.Format(time.RFC3339Nano)] = normalized
	}

	result := make([]time.Time, 0, len(unique))
	for _, value := range unique {
		result = append(result, value)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Before(result[j])
	})

	return result
}

func generateOccurrences(input CreateInput) ([]time.Time, error) {
	switch input.Recurrence.Type {
	case taskdomain.RecurrenceDaily:
		return generateDailyOccurrences(*input.ScheduledAt, *input.Recurrence.IntervalDays, dailyOccurrencesLimit), nil
	case taskdomain.RecurrenceMonthly:
		return generateMonthlyOccurrences(*input.ScheduledAt, *input.Recurrence.DayOfMonth, monthlyOccurrencesLimit), nil
	case taskdomain.RecurrenceSpecificDates:
		return cloneOccurrenceTimes(input.Recurrence.SpecificDates), nil
	case taskdomain.RecurrenceParity:
		return generateParityOccurrences(*input.ScheduledAt, *input.Recurrence.Parity, parityOccurrencesLimit), nil
	case taskdomain.RecurrenceNone:
		return nil, nil
	default:
		return nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}
}

func generateDailyOccurrences(start time.Time, intervalDays int, count int) []time.Time {
	result := make([]time.Time, 0, count)
	current := start.UTC()

	for i := 0; i < count; i++ {
		result = append(result, current)
		current = current.AddDate(0, 0, intervalDays)
	}

	return result
}

func generateMonthlyOccurrences(start time.Time, dayOfMonth int, count int) []time.Time {
	result := make([]time.Time, 0, count)
	current := start.UTC()

	year, month, _ := current.Date()
	hour, minute, second := current.Clock()
	nanosecond := current.Nanosecond()
	location := time.UTC

	for len(result) < count {
		candidate := time.Date(year, month, dayOfMonth, hour, minute, second, nanosecond, location)
		if candidate.Month() == month && !candidate.Before(current) {
			result = append(result, candidate)
		}

		nextMonth := time.Date(year, month, 1, hour, minute, second, nanosecond, location).AddDate(0, 1, 0)
		year, month, _ = nextMonth.Date()
	}

	return result
}

func generateParityOccurrences(start time.Time, parity taskdomain.Parity, count int) []time.Time {
	result := make([]time.Time, 0, count)
	current := start.UTC()
	hour, minute, second := current.Clock()
	nanosecond := current.Nanosecond()

	for len(result) < count {
		if matchesParity(current.Day(), parity) {
			result = append(result, current)
		}

		next := current.AddDate(0, 0, 1)
		current = time.Date(next.Year(), next.Month(), next.Day(), hour, minute, second, nanosecond, time.UTC)
	}

	return result
}

func matchesParity(day int, parity taskdomain.Parity) bool {
	switch parity {
	case taskdomain.ParityEven:
		return day%2 == 0
	case taskdomain.ParityOdd:
		return day%2 != 0
	default:
		return false
	}
}

func cloneOccurrenceTimes(values []time.Time) []time.Time {
	if len(values) == 0 {
		return nil
	}

	result := make([]time.Time, 0, len(values))
	for _, value := range values {
		result = append(result, value.UTC())
	}

	return result
}

func timePtr(value time.Time) *time.Time {
	v := value.UTC()
	return &v
}
