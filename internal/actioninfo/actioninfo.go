package actioninfo

import "log"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println("error parsing: %w", err)
			continue
		}
		_, err = dp.ActionInfo()
		if err != nil {
			log.Println("error info: %w", err)
			continue
		}
	}
}
