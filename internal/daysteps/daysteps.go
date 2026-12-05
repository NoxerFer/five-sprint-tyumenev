package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	spentEnergy "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	partsOfData := strings.Split(datastring, ",")
	if len(partsOfData) != 2 {
		return fmt.Errorf("count of elements not valid")
	}
	ds.Steps, err = strconv.Atoi(partsOfData[0])
	if err != nil {
		return fmt.Errorf("error conversation in func Parse to int: %s", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("count of steps not valid")
	}
	ds.Duration, err = time.ParseDuration(partsOfData[1])
	if err != nil {
		return fmt.Errorf("error convertation to duration not valid: %s", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("uncorrect duration(<=0)")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distanceOftraining := spentEnergy.Distance(ds.Steps, ds.Personal.Height)
	caloriesSpent, err := spentEnergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error in Action Info: %s", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distanceOftraining, caloriesSpent), nil

}
