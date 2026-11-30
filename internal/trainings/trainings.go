package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const (
	runningTrainingType = "Бег"
	walkingTrainingType = "Ходьба"
)

var ErrUnknownTrainingType = errors.New("trainings: неизвестный тип тренировки")

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	params := strings.Split(datastring, ",")
	if len(params) != 3 {
		return fmt.Errorf("trainings: строка %q должна содержать 3 значения через запятую", datastring)
	}

	steps, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("trainings: не удалось распознать количество шагов в %q: %w", params[0], err)
	}

	if steps <= 0 {
		return fmt.Errorf("trainings: количество шагов должно быть больше нуля, получено %d", steps)
	}

	duration, err := time.ParseDuration(params[2])
	if err != nil {
		return fmt.Errorf("trainings: не удалось распознать длительность в %q: %w", params[2], err)
	}

	if duration <= 0 {
		return fmt.Errorf("trainings: длительность должна быть больше нуля, получено %v", duration)
	}

	t.Steps = steps
	t.TrainingType = params[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case runningTrainingType:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case walkingTrainingType:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", ErrUnknownTrainingType
	}

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
