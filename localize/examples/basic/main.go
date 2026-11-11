package main

import (
	"fmt"
	"log"

	"github.com/tavocg/go-kick/localize/examples/basic/i18n"
)

func main() {
	l, err := i18n.Load()
	if err != nil {
		log.Fatal(err)
	}
	translate := l.LocalizerFunc("es-CR,es;q=0.9,en;q=0.8")
	fmt.Println(translate("hello", struct{ Name string }{Name: "Ana"}))
	fmt.Println(translate("location", struct{ Name string }{"Ana"}, struct{ City string }{"San José"}))
	fmt.Println(translate("names", []string{"Ana", "Luis"}))
}
