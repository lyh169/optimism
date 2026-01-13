// Cdk-Erigon hardcoded fork configurations

package rollup

import (
	"github.com/ethereum/go-ethereum/log"
)

// Cdk-Erigon Chain IDs
const (
	CdkErigonMainnetChainID = 4200   // Cdk-Erigon mainnet
	CdkErigonTestnetChainID = 686868 // Cdk-Erigon testnet
)

// CdkErigonForkConfig defines fork time overrides for specific Cdk-Erigon chains.
// Only fork times that need to be hardcoded are defined here.
// Other configuration fields are read from rollup.json.
type CdkErigonForkConfig struct {
	ChainID     uint64
	NetworkName string
	// Only define fork times that need to be hardcoded
	// For example JovianTime and others when needed
	//JovianTime *uint64
}

// CdkErigonHardcodedForks stores hardcoded fork configurations for all Cdk-Erigon chains.
var CdkErigonHardcodedForks = map[uint64]*CdkErigonForkConfig{
	CdkErigonMainnetChainID: {
		ChainID:     CdkErigonMainnetChainID,
		NetworkName: "cdkErigon-mainnet",
	},
	CdkErigonTestnetChainID: {
		ChainID:     CdkErigonTestnetChainID,
		NetworkName: "cdkErigon-testnet",
	},
}

// ApplyCdkErigonHardcodedForks applies Cdk-Erigon hardcoded fork configuration based on ChainID.
// This function only overrides specific fork times, keeping other configuration from the source.
func ApplyCdkErigonHardcodedForks(cfg *Config) *Config {
	if cfg == nil || cfg.L2ChainID == nil {
		log.Warn("Cdk-Erigon: No rollup config provided, no modifications needed")
		return cfg
	}

	chainID := cfg.L2ChainID.Uint64()
	cdkErigonForks, exists := CdkErigonHardcodedForks[chainID]

	if !exists {
		return cfg
	}

	log.Info("Cdk-Erigon: Applying hardcoded fork configuration",
		"chainID", chainID,
		"network", cdkErigonForks.NetworkName)

	//For example apply JovianTime
	//if cdkErigonForks.JovianTime != nil {
	//	// If config already has a value and it differs, log a warning but still override
	//	if cfg.JovianTime != nil && *cfg.JovianTime != *cdkErigonForks.JovianTime {
	//		log.Warn("Cdk-Erigon: Overriding rollup config JovianTime with hardcoded value",
	//			"chainID", chainID,
	//			"rollupConfig", *cfg.JovianTime,
	//			"hardcoded", *cdkErigonForks.JovianTime)
	//	}
	//	cfg.JovianTime = cdkErigonForks.JovianTime
	//	log.Info("Cdk-Erigon: Applied JovianTime", "chainID", chainID, "time", *cdkErigonForks.JovianTime)
	//} else {
	//	// Hardcoded as nil, ensure it's not activated
	//	if cfg.JovianTime != nil {
	//		log.Info("Cdk-Erigon: Disabling JovianTime (hardcoded as nil)",
	//			"chainID", chainID,
	//			"previousValue", *cfg.JovianTime)
	//		cfg.JovianTime = nil
	//	}
	//}

	return cfg
}
