package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	spentEnergy "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	partsOfData := strings.Split(datastring, ",")
	if len(partsOfData) != 3 {
		return fmt.Errorf("count of elements not valid")
	}
	t.Steps, err = strconv.Atoi(partsOfData[0])
	if err != nil {
		return fmt.Errorf("error conversation in func Parse to int: %s", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("count of steps not valid")
	}
	t.TrainingType = partsOfData[1]
	t.Duration, err = time.ParseDuration(partsOfData[2])
	if err != nil {
		return fmt.Errorf("error convertation to duration not valid: %s", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("uncorrect duration(<=0)")
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distanceOftraining := spentEnergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentEnergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		spentCalor, err := spentEnergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distanceOftraining, meanSpeed, spentCalor), nil
	case "Бег":
		spentCalor, err := spentEnergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distanceOftraining, meanSpeed, spentCalor), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
