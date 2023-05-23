package launcher

import (
	"github.com/ethereum/go-ethereum/params"
)

var (
	Bootnodes = []string{
		"enode://def876a58e29ec42919533f9991aa63eaa2864d502c72a4e9c68bd99778542370c28d4aec23c37bd4e5a382d62e130b419b018a83098aaaa371656db53c62b68@135.181.135.35:15060",
		"enode://14d59e771428aff1c6feaedf431d1c0eac401897490435f995b70e8f530a8a405f85fa350bdbb7e66002831a0c8cb250cc4e6dd434fd89c0017dbcf63cd77094@65.108.15.158:15060",
		"enode://b6cf8f5f6d42b433065e0314fca4a86864daf0ab8edee37bd28b800e929a7e5591fc50e2c1215089c9c94ba25fe125ecc8eacb8245d3b7717c87030d37dfce18@65.21.195.174:15060",
	}
)

func overrideParams() {
	params.MainnetBootnodes = []string{}
	params.RopstenBootnodes = []string{}
	params.RinkebyBootnodes = []string{}
	params.GoerliBootnodes = []string{}
}
