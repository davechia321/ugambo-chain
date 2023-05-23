package launcher

import (
	"github.com/ethereum/go-ethereum/params"
)

var (
	Bootnodes = []string{
		"enode://4a51ab56ec880bda3416e10aaff04efebbc41a73a3708a4ca078961a3a0a7c06d52c6efa191acfae9dd81edecf4a521a44d57de2a0cdf764de3e70dcd18c02cb@135.181.135.35:15060",
		"enode://cb825281df22b34c2becb9ba297050e8b1965d9e5bcd836b5661d5bed7a357bc25d63b3c5bfcb5ace878ac42049ada0f59054b4c0377c43a22b59699ab71d7fc@65.108.15.158:15060",
		"enode://ca9e3a817ff0f24876c23f74c1452be02cb351a1f0010a5d45091a0f166eb680fd9ba563ad3bdfa9654e654e2902bbc599848f1efc1199fd3e4fecc90cb91ec1@65.21.195.174:15060",
	}
)

func overrideParams() {
	params.MainnetBootnodes = []string{}
	params.RopstenBootnodes = []string{}
	params.RinkebyBootnodes = []string{}
	params.GoerliBootnodes = []string{}
}
