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
	dataParse := strings.Split(data, ",")
	if len(dataParse) != 3 {
		return 0, "", 0, errors.New("Некоректные данные на входе")
	}
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("Некоректное количество шагов")
	}
	duration, err := time.ParseDuration(dataParse[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("Некоректное время")
	}
	return steps, dataParse[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	len := float64(steps) * stepLen
	len = len / mInKm
	return len
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	len := distance(steps, height)
	speed := len / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var result string
	steps, training, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch training {
	case "Бег":
		len := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calorie, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training, duration.Hours(), len, speed, calorie)

	case "Ходьба":
		len := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calorie, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training, duration.Hours(), len, speed, calorie)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if height <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if duration <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	speed := meanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if height <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	if duration <= 0 {
		return 0, errors.New("Некоректное количество шагов")
	}
	speed := meanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH * walkingCaloriesCoefficient, nil
}
