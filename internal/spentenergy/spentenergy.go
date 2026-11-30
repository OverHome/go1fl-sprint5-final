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

var (
	ErrInvalidSteps    = errors.New("spentenergy: количество шагов должно быть больше нуля")
	ErrInvalidWeight   = errors.New("spentenergy: вес должен быть больше нуля")
	ErrInvalidHeight   = errors.New("spentenergy: рост должен быть больше нуля")
	ErrInvalidDuration = errors.New("spentenergy: продолжительность должна быть больше нуля")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := spentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	return spentCalories(steps, weight, height, duration)
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	return float64(steps) * stepLength / mInKm
}

func spentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrInvalidSteps
	}

	if weight <= 0 {
		return 0, ErrInvalidWeight
	}

	if height <= 0 {
		return 0, ErrInvalidHeight
	}

	if duration <= 0 {
		return 0, ErrInvalidDuration
	}

	speed := MeanSpeed(steps, height, duration)

	return weight * speed * duration.Minutes() / minInH, nil
}
