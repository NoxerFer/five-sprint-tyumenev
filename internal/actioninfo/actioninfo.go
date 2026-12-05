package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, datastring := range dataset {
		if err := dp.Parse(datastring); err != nil {
			log.Printf("error parsing of string: %s", err)
			continue
		}
		infoActivity, err := dp.ActionInfo()
		if err != nil {
			log.Printf("error action info of string: %s", err)
		}
		fmt.Println(infoActivity)
	}
}
