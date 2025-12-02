package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	dataParse := strings.Split(data, ",")
	if len(dataParse) != 2 {
		log.Println(errors.New("Невереный вид данных на входе"))
		return 0, 0, errors.New("Невереный вид данных на входе")
	}
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if steps <= 0 {
		log.Println(errors.New("Некоректное количество шагов"))
		return 0, 0, errors.New("Некоректное количество шагов")
	}
	duration, err := time.ParseDuration(dataParse[1])
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if duration <= 0 {
		log.Println(errors.New("Некоректное время"))
		return 0, 0, errors.New("Некоректное время")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distance := float64(steps) * stepLength
	distance = distance / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
