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
	tr := l.NewTranslator("es-CR,es;q=0.9,en;q=0.8")
	fmt.Println(tr.Translate("hello", struct{ Name string }{Name: "Ana"}))
	fmt.Println(tr.Translate("location", struct{ Name string }{"Ana"}, struct{ City string }{"San José"}))
	fmt.Println(tr.Translate("names", []string{"Ana", "Luis"}))
}
