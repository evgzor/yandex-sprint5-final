package trainings

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	stringSlice := strings.Split(datastring, ",")
	if len(stringSlice) != 3 {
		return fmt.Errorf("некорректный формат данных: %s", datastring)
	}

	steps, err := strconv.Atoi(stringSlice[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("Steps Errors")
	}

	if len(stringSlice[1]) < 2 {
		return fmt.Errorf("Action type Errors")
	}

	action := stringSlice[1]

	duration, err := time.ParseDuration(stringSlice[2])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("Steps Errors")
	}

	t.Steps = steps
	t.TrainingType = action
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	dist := spentenergy.Distance(t.Steps, t.Height)

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	str := "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n"

	switch t.TrainingType {
	case "Бег":
		caloriesRun, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(str, t.TrainingType, t.Duration.Hours(), dist, speed, caloriesRun), nil
	case "Ходьба":
		caloriesWalk, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(str, t.TrainingType, t.Duration.Hours(), dist, speed, caloriesWalk), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
