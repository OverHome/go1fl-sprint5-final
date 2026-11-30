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
	params := strings.Split(datastring, ",")
	if len(params) != 2 {
		return fmt.Errorf("daysteps: строка %q должна содержать 2 значения через запятую", datastring)
	}

	steps, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("daysteps: не удалось распознать количество шагов в %q: %w", params[0], err)
	}

	if steps <= 0 {
		return fmt.Errorf("daysteps: количество шагов должно быть больше нуля, получено %d", steps)
	}

	duration, err := time.ParseDuration(params[1])
	if err != nil {
		return fmt.Errorf("daysteps: не удалось распознать длительность в %q: %w", params[1], err)
	}

	if duration <= 0 {
		return fmt.Errorf("daysteps: длительность должна быть больше нуля, получено %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories), nil
}
