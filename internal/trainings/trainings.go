package trainings

import (
	"errors"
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
	tokens := strings.Split(datastring, ",")

	if len(tokens) != 3 {
		return fmt.Errorf("datastring must be 3 comma separated values, got '%v'", datastring)
	}

	steps, err := strconv.Atoi(tokens[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("number of steps must be greater than 0, got '%v'", steps)
	}

	duration, err := time.ParseDuration(tokens[2])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("duration must be greater than 0, got '%v'", duration)
	}

	t.Steps = steps
	t.TrainingType = tokens[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var calories float64

	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		// Русский текст ошибки согласно тз
		err := errors.New("неизвестный тип тренировки")
		return "", err
	}

	output := fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		spentenergy.Distance(t.Steps, t.Height),
		spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration), calories)

	return output, nil
}
