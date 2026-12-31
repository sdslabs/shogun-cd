package cliutils

import (
	"fmt"
	"math/rand/v2"
)

var adjectives = []string{
	"brave", "calm", "clever", "eager", "gentle", "happy", "jolly", "kind",
	"lively", "lucky", "mighty", "noble", "proud", "quick", "quiet", "shiny",
	"silent", "sunny", "swift", "witty",
}

var animals = []string{
	"otter", "falcon", "panda", "tiger", "koala", "hydra", "lynx", "heron",
	"badger", "dolphin", "fox", "gecko", "ibis", "jaguar", "lemur", "moose",
	"owl", "raven", "wolf", "yak",
}

func RandomAlias() string {
	adj := adjectives[rand.IntN(len(adjectives))]
	animal := animals[rand.IntN(len(animals))]
	num := 1000 + rand.IntN(9000)
	return fmt.Sprintf("%s-%s-%d", adj, animal, num)
}
