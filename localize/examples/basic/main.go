package main

import (
	"fmt"

	"github.com/tavocg/go-kick/localize"
	_ "github.com/tavocg/go-kick/localize/examples/basic/i18n"
)

func main() {
	tr := localize.Translator("es-CR,es;q=0.9,en;q=0.8")
	fmt.Println(tr("hello", struct{ Name string }{Name: "Ana"}))
	fmt.Println(tr("location", struct{ Name string }{"Ana"}, struct{ City string }{"San José"}))
	fmt.Println(tr("names", []string{"Ana", "Luis"}))
}
