package main

import (
	log "github.com/sirupsen/logrus"
)

var a int

func main() {

	log.SetFormatter(&log.JSONFormatter{})

	for i := 0; i <= 10; i++ {
		a += i * i

		log.Infof("i = %d a = %d", i, a)
	}
}
