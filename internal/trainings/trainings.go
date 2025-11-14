package trainings

import (
	"fmt"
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
	dataSlice := strings.Split(datastring, ",")

	if len(dataSlice) != 3 {
		return fmt.Errorf("Длина слайса не равна 3")
	}

	steps, err := strconv.Atoi(dataSlice[0])

	if err != nil {
		return fmt.Errorf("Ошибка преобразования в int")
	}

	if steps <= 0 {
		return fmt.Errorf("Количество шагов меньше или равно 0")
	}

	t.Steps = steps
	t.TrainingType = dataSlice[1]

	duration, err := time.ParseDuration(dataSlice[2])

	if err != nil {
		return fmt.Errorf("Ошибка преобразования в int")
	}

	if duration <= 0 {
		return fmt.Errorf("Продолжительность прогулки меньше или равно 0")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)

	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	runningCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

	if err != nil {
		return "", fmt.Errorf("Ошибка при подсчете потраченных калорий после пробежки")
	}

	walkingCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

	if err != nil {
		return "", fmt.Errorf("Ошибка при подсчете потраченных калорий после прогулки")
	}

	InfoRunning := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, averageSpeed, runningCalories)
	InfoWalking := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, averageSpeed, walkingCalories)

	switch t.TrainingType {
	case "Бег":
		return InfoRunning, nil
	case "Ходьба":
		return InfoWalking, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
