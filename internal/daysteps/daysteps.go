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
	tokens := strings.Split(datastring, ",")

	if len(tokens) != 2 {
		return fmt.Errorf("datastring must be 2 comma separated values, got '%v'", datastring)
	}

	steps, err := strconv.Atoi(tokens[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("number of steps must be greater than 0, got '%v'", steps)
	}

	duration, err := time.ParseDuration(tokens[1])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("duration must be greater than 0, got '%v'", duration)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	output := fmt.Sprintf("Количество шагов: %v.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		spentenergy.Distance(ds.Steps, ds.Height),
		calories)

	return output, nil
}
