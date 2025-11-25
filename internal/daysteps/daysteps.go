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
	// TODO: реализовать функцию

	parts := strings.Split(data, ",")

	if len(parts) != 2 {
		err := errors.New("data parse error")
		return 0, time.Duration(0), err
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, time.Duration(0), err
	}

	if steps <= 0 {
		err := errors.New("the number of steps is less than or equal to 0")
		return 0, time.Duration(0), err
	}

	dur, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, time.Duration(0), err
	}

	if dur <= 0 {
		return 0, 0, errors.New("duration must be greater than 0")
	}

	return steps, dur, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, dur, err := parsePackage(data)
	if err != nil {
		log.Print(err)
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)

	if err != nil {
		log.Print(err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

	return result

}
