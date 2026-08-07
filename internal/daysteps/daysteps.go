package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("Invalid format")
	}

	stepStrRaw := parts[0]
	durationStrRaw := parts[1]

	stepsStr := strings.TrimSpace(stepStrRaw)
	durationStr := strings.TrimSpace(durationStrRaw)

	if stepsStr != stepStrRaw {
		return fmt.Errorf("Step value have space")
	}
	if durationStr != durationStrRaw {
		return fmt.Errorf("Duration value have space")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("Invalid step value %q: %w", stepsStr, err)
	}
	if steps <= 0 {
		return fmt.Errorf("Step value must be positive: %d", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("Invalid duration value %q: %w", durationStr, err)
	}
	if duration <= 0 {
		return fmt.Errorf("Duration must be positive: %v", duration)
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceKm := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	info := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distanceKm,
		calories,
	)

	return info, nil
}
