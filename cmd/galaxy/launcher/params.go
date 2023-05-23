package launcher

import (
	"github.com/ethereum/go-ethereum/params"
)

var (
	Bootnodes = []string{
		"enode://a41ded20d6eed67329bf2fc09c26fcd33a8f7c874ac087f4142413076cd0c479cb580f9045f14218248554a420767cee8c80279022a638c98a03293add3b9797@161.97.151.254:15060",
		"enode://3680c163daf4541156d0feb0af04484e1fb658c643921ad8e67dbeb2c4dd5f1e18028a6fff541f89f7db5d52855ccea2de2752119348457a1d4b20c66c71d982@75.119.148.20:15060",
		"enode://5bb1641f0a0c733547f6d086a62f28fe04b2487948e92c22bf4946e81cdff49e27a1bfa20fb9fa54187aa8c8dfd51256ad944066dbdd47e5a04e97a43d27285d@75.119.131.84:15060",
	}
)

func overrideParams() {
	params.MainnetBootnodes = []string{}
	params.RopstenBootnodes = []string{}
	params.RinkebyBootnodes = []string{}
	params.GoerliBootnodes = []string{}
}
