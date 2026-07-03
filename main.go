// Command consumer imports all four independent modules from
// go-multimodule-poc to demonstrate that a downstream consumer resolves
// each of them independently, with Minimal Version Selection picking a
// single shared-lib version across three different requirers.
package main

import (
	"fmt"

	shopping "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/version"
	estargz "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz/version"
	ipfs "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs/version"

	estargzpkg "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz/pkg"
	ipfspkg "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs/pkg"

	"github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib/logger"
)

func main() {
	log := logger.New("consumer")
	log.Info("module versions: shopping-svc=%s estargz=%s ipfs=%s",
		shopping.Version, estargz.Version, ipfs.Version)

	fmt.Println(estargzpkg.NewReader().Describe())
	fmt.Println(ipfspkg.NewClient().Cat("bafy-example"))
}
