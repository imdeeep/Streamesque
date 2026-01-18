package main

import (
	"log"

	"streamlog/internal/consumer"
	"streamlog/internal/sink"
)

func main() {
	store, err := consumer.NewOffsetStore("data/meta/consumer_offset")
	if err != nil {
		log.Fatal(err)
	}

	startOffset, _ := store.Load()

	mongoSink, err := sink.NewMongoSink(
		"mongodb+srv://user_db_user:JopOuZjQrWWXNOPv@cluster0.14z5tzl.mongodb.net/?appName=Cluster0",
		"streamlog",
		"events",
	)
	if err != nil {
		log.Fatal(err)
	}

	c, err := consumer.NewConsumer("data", startOffset, store, mongoSink)
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(c.Start())
}
