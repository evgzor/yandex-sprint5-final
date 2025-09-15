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
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Некоректные данные")
	}

	speed := MeanSpeed(steps, height, duration)

	result := walkingCaloriesCoefficient * weight * speed * (duration.Minutes() / float64(minInH))

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("incorrect data: %d, %.2f, %.2f, %s", steps, weight, height, duration)
	}

	speed := MeanSpeed(steps, height, duration)

	minutes := duration.Minutes()

	result := weight * speed * minutes / float64(minInH)

	return result, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}
	speed := Distance(steps, height) / duration.Hours()

	return speed
}

func Distance(steps int, height float64) float64 {
	lenght := height * stepLengthCoefficient

	result := float64(steps) * lenght / mInKm

	return result
}
