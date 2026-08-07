package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("Steps <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("Weight <= 0")
	}
	if height <= 0 {
		return 0, errors.New("Height <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("Duration <= 0")
	}
	meanSpeedValue := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeedValue * durationInMinutes) / minInH
	calories = calories * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("Steps <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("Weight <= 0")
	}
	if height <= 0 {
		return 0, errors.New("Height <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("Duration <= 0")
	}
	meanSpeedValue := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeedValue * durationInMinutes) / minInH

	return calories, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distanceKm := Distance(steps, height)
	hours := duration.Hours()
	return distanceKm / hours
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	stepSize := height * stepLengthCoefficient

	distance := (stepSize * float64(steps)) / float64(mInKm)

	return distance
}
