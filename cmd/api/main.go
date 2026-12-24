package main

import (
	"github.com/alexandrejonathas/golang-api-integracao-llms/configuration"
)

func main() {
	if err := configuration.NewApplication().Start(); err != nil {
		panic("error on start app")
	}
}