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
	stringSlice := strings.Split(data, ",")
	if len(stringSlice) != 3 {
		return 0, "", 0, errors.New("Неверный формат")
	}
	steps, err := strconv.Atoi(stringSlice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("неверные шаги")
	}
	stringDuration := stringSlice[2]
	duration, err := time.ParseDuration(stringDuration)
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("неверная продолжительность")
	}
	activity := stringSlice[1]
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLenght := height * stepLengthCoefficient
	materDistance := float64(steps) * stepLenght
	kiloDistance := materDistance / mInKm
	return kiloDistance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	kiloDistance := distance(steps, height)
	averageSpeed := kiloDistance / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка:", err)
		return "", err
	}
	if steps <= 0 {
		return "", errors.New("неверные шаги")
	}
	if duration <= 0 {
		return "", errors.New("неверное время")
	}
	switch activity {
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		averageSpeed := meanSpeed(steps, height, duration)
		distanceKm := distance(steps, height)
		durationH := duration.Hours()
		line := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durationH, distanceKm, averageSpeed, calories)
		return line, nil
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		averageSpeed := meanSpeed(steps, height, duration)
		distanceKm := distance(steps, height)
		durationH := duration.Hours()
		line := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durationH, distanceKm, averageSpeed, calories)
		return line, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Неверный формат")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	runCalories := (weight * averageSpeed * durationInMinutes) / minInH
	return runCalories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Неверный формат")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * averageSpeed * durationInMinutes) / minInH
	walkCalories := calories * walkingCaloriesCoefficient
	return walkCalories, nil
}
