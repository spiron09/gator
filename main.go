package main

import (
	"fmt"
	"log"

	"github.com/spiron09/gator/internal/config"
)
func main () {
	cfg,err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	config.SetUser("Bharath",cfg)

	newcfg , err := config.Read()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("DbUrl: %v\nCurrentUser: %v\n",newcfg.DbUrl,newcfg.CurrentUserName)

}