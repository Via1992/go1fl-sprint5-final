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

func (ds *DaySteps) Parse(datastring string) (err error) {
	stringSlice := strings.Split(datastring, ",")

	if len(stringSlice) != 2 {
		return fmt.Errorf("Длина слайса не равна 2")
	}

	steps, err := strconv.Atoi(stringSlice[0])

	if err != nil {
		return fmt.Errorf("Ошибка приобразования в число")
	}

	if steps <= 0 {
		return fmt.Errorf("Количество шагов меньше или равно 0")
	}

	duration, err := time.ParseDuration(stringSlice[1])

	if err != nil {
		return fmt.Errorf("Ошибка приобразования в time.Duration")
	}

	if duration <= 0 {
		return fmt.Errorf("Продолжительность прогулки меньше или равно 0")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("Ошибка в расчете калорий")
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)

	return result, nil
}
