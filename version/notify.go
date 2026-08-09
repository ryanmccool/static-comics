package version

import (
	"fmt"
	"github.com/ryanmccool/static-comics/color"
	"github.com/ryanmccool/static-comics/constant"
	"github.com/ryanmccool/static-comics/key"
	"github.com/ryanmccool/static-comics/style"
	"github.com/spf13/viper"
)

func Notify() {
	if !viper.GetBool(key.CliVersionCheck) {
		return
	}

	version, err := Latest()
	if err != nil || version == "" {
		return
	}
	comp, err := Compare(version, constant.Version)
	if err != nil || comp <= 0 {
		return
	}

	fmt.Printf(`
%s New version is available %s %s
%s

`,
		style.Fg(color.Green)("▇▇▇"),
		style.Bold(version),
		style.Faint(fmt.Sprintf("(You're on %s)", constant.Version)),
		style.Faint("https://github.com/ryanmccool/static-comics/releases/tag/v"+version),
	)

}
