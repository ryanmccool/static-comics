package main

import (
	"github.com/ryanmccool/static-comics/cmd"
	"github.com/ryanmccool/static-comics/config"
	"github.com/ryanmccool/static-comics/log"
	"github.com/samber/lo"
)

func main() {
	lo.Must0(config.Setup())
	lo.Must0(log.Setup())
	cmd.Execute()
}
