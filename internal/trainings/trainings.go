package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return fmt.Errorf("Invalid format")
	}
	stepStr := strings.TrimSpace(parts[0])
	action := strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])

	steps, err := strconv.Atoi(stepStr)
	if err != nil {
		return fmt.Errorf("Invalide step value %q: %w", stepStr, err)
	}
	if steps <= 0 {
		return fmt.Errorf("Steps must be positive  %d", steps)
	}
	t.Steps = steps

	if action == "" {
		return fmt.Errorf("Action cannot be empty")
	}
	t.TrainingType = action

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("Invalid duration value %q: %w", durationStr, err)
	}
	if duration <= 0 {
		return fmt.Errorf("Duration must be positive, got %v", duration)
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceKm := spentenergy.Distance(t.Steps, t.Height)
	speedKmH := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64

	switch t.TrainingType {
	case "Бег":
		cal, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = cal

	case "Ходьба":
		cal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = cal

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	info := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distanceKm,
		speedKmH,
		calories,
	)

	return info, nil
}
