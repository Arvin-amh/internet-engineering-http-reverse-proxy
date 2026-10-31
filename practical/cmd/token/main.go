package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"web-programming/http-practical/internal/token"
)

func main() {
	keyFile := flag.String("key-file", ".secrets/jwt.key", "path to the signing key")
	subject := flag.String("subject", "student", "token subject")
	lifetime := flag.Duration("ttl", 15*time.Minute, "token lifetime (maximum 1 hour)")
	flag.Parse()
	key, err := token.ReadKey(*keyFile)
	if err != nil {
		log.Fatal(err)
	}
	value, err := token.Issue(key, *subject, *lifetime)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(value)
}
