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
		return 0, fmt.Errorf("count of steps not valid")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("count of weight not valid")
	}
	if height <= 0 {
		return 0, fmt.Errorf("count of height not valid")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration not valid")
	}
	srSpeed := MeanSpeed(steps, height, duration)
	durationInMins := duration.Minutes()
	return ((weight * srSpeed * durationInMins) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("count of steps not valid")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("count of weight not valid")
	}
	if height <= 0 {
		return 0, fmt.Errorf("count of height not valid")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration not valid")
	}
	srSpeed := MeanSpeed(steps, height, duration)
	durationInMins := duration.Minutes()
	return (weight * srSpeed * durationInMins) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceInKm := Distance(steps, height)
	return distanceInKm / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height
	return (float64(steps) * stepLength) / mInKm
}
