package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func (ds *DaySteps) Parse(datastring string) (err error) {
	stringSlice := strings.Split(datastring, ",")
	if len(stringSlice) != 2 {
		return fmt.Errorf("incorrect data format: %s", datastring)
	}

	steps, err := strconv.Atoi(stringSlice[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("steps errors")
	}

	duration, err := time.ParseDuration(stringSlice[1])

	if err != nil {
		return err
	}

	if duration.Seconds() <= 0 {
		return fmt.Errorf("steps errors")
	}

	ds.Duration = duration
	ds.Steps = steps

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 || ds.Duration.Seconds() == 0 {
		return "", fmt.Errorf("Error data")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	caloriesWalk, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, caloriesWalk), nil
}
