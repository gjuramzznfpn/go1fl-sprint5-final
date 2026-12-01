package spentenergy

import (
	"fmt"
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
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be greater than 0, got '%v'", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0, got '%v'", steps)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than 0, got '%v'", steps)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0, got '%v'", steps)
	}

	return walkingCaloriesCoefficient * weight * MeanSpeed(steps, height, duration) * duration.Minutes() / minInH, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be greater than 0, got '%v'", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0, got '%v'", steps)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than 0, got '%v'", steps)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0, got '%v'", steps)
	}

	return weight * MeanSpeed(steps, height, duration) * duration.Minutes() / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return stepLengthCoefficient * height * float64(steps) / mInKm
}
