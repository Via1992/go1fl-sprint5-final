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
		return 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равно 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равно 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность бега меньше или равно 0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := float64(duration) / float64(time.Minute)

	calories := (weight * averageSpeed * durationInMinutes) / float64(60)

	caloriesWalking := calories * walkingCaloriesCoefficient

	return caloriesWalking, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равно 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равно 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность бега меньше или равно 0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := float64(duration) / float64(time.Minute)

	caloriesRunning := (weight * averageSpeed * durationInMinutes) / minInH

	return caloriesRunning, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	if steps <= 0 {
		return 0
	}

	distanceTraining := Distance(steps, height)

	durationInHours := float64(duration) / float64(time.Hour)

	averageSpeed := distanceTraining / durationInHours

	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	stepLegnth := height * stepLengthCoefficient
	distance := (stepLegnth * float64(steps)) / float64(mInKm)

	return distance
}
