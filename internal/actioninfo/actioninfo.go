package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for i, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("Error parsing %d (%q): %v", i, data, err)
			continue
		}

		report, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Error report %d: %v", i, err)
			continue
		}

		fmt.Println(report)
	}

}
