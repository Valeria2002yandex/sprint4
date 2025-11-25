package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	parts := strings.Split(data, ",")

	if len(parts) != 3 {
		err := errors.New("data parse error")
		return 0, "", time.Duration(0), err
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if steps <= 0 {
		err := errors.New("the number of steps is negative or equal to zero")
		return 0, "", time.Duration(0), err
	}

	durationStr, err := time.ParseDuration(parts[2])

	if err != nil {
		return 0, "", time.Duration(0), err
	}

	if durationStr <= time.Duration(0) {
		err := errors.New("the duration of the activity is too short")
		return 0, "", time.Duration(0), err
	}

	return steps, parts[1], durationStr, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLenght := height * stepLengthCoefficient

	return float64(steps) * stepLenght / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= time.Duration(0) {
		return 0.0
	}

	dist := distance(steps, height)

	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	switch activity {
	case "Бег":
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, duration)

		calories, err := RunningSpentCalories(steps, weight, height, duration)

		if err != nil {
			return "", err
		}

		result := fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			duration.Hours(), dist, averageSpeed, calories)

		return result, nil

	case "Ходьба":
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, duration)

		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			duration.Hours(), dist, averageSpeed, calories)

		return result, nil

	default:

		err := errors.New("неизвестный тип тренировки")
		return "", err
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		err := errors.New("the number of steps is negative or equal to zero")
		return 0.0, err
	}

	if weight <= 0 {
		err := errors.New("the user's weight is negative or zero")
		return 0.0, err
	}

	if height <= 0 {
		err := errors.New("the user's height is negative or zero")
		return 0.0, err
	}

	if duration <= time.Duration(0) {
		err := errors.New("the running time is too short")
		return 0.0, err
	}

	averageSpeed := meanSpeed(steps, height, duration)
	calories := weight * averageSpeed * duration.Minutes() / minInH
	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps <= 0 {
		err := errors.New("the number of steps is negative or equal to zero")
		return 0.0, err
	}

	if weight <= 0 {
		err := errors.New("the user's weight is negative or zero")
		return 0.0, err
	}

	if height <= 0 {
		err := errors.New("the user's height is negative or zero")
		return 0.0, err
	}

	if duration <= time.Duration(0) {
		err := errors.New("the walking time is too short")
		return 0.0, err
	}
	averageSpeed := meanSpeed(steps, height, duration)

	calories := weight * averageSpeed * duration.Minutes() / minInH

	return calories * walkingCaloriesCoefficient, nil

}
