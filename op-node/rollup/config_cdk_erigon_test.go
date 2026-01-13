package rollup

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCdkErigonHardcodedForks(t *testing.T) {
	t.Run("CdkErigonMainnetChainID", func(t *testing.T) {
		cfg, exists := CdkErigonHardcodedForks[CdkErigonMainnetChainID]
		require.True(t, exists, "Cdk-Erigon mainnet config should exist")
		assert.Equal(t, uint64(CdkErigonMainnetChainID), cfg.ChainID)
		assert.Equal(t, "cdkErigon-mainnet", cfg.NetworkName)

	})

	t.Run("CdkErigonTestnetChainID", func(t *testing.T) {
		cfg, exists := CdkErigonHardcodedForks[CdkErigonTestnetChainID]
		require.True(t, exists, "Cdk-Erigon testnet config should exist")
		assert.Equal(t, uint64(CdkErigonTestnetChainID), cfg.ChainID)
		assert.Equal(t, "cdkErigon-testnet", cfg.NetworkName)
	})
}

func TestApplyCdkErigonHardcodedForks(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		result := ApplyCdkErigonHardcodedForks(nil)
		assert.Nil(t, result)
	})

	t.Run("nil L2ChainID", func(t *testing.T) {
		cfg := &Config{
			L2ChainID: nil,
		}
		result := ApplyCdkErigonHardcodedForks(cfg)
		assert.Equal(t, cfg, result)
	})

	t.Run("non-CdkErigon chain", func(t *testing.T) {
		jovianTime := uint64(100)
		cfg := &Config{
			L2ChainID:  big.NewInt(10), // OP Mainnet
			JovianTime: &jovianTime,
		}
		result := ApplyCdkErigonHardcodedForks(cfg)
		assert.Equal(t, cfg, result)
		assert.Equal(t, uint64(100), *result.JovianTime)
	})
}

func TestApplyCdkErigonHardcodedForksEdgeCases(t *testing.T) {
	t.Run("CdkErigon chain with nil JovianTime in config and nil in hardcoded", func(t *testing.T) {
		// Create a temporary config with nil JovianTime
		// This tests the else branch where cdkErigonForks.JovianTime is nil
		// We need to temporarily modify CdkErigonHardcodedForks for this test
		originalMainnet := CdkErigonHardcodedForks[CdkErigonMainnetChainID]
		defer func() {
			CdkErigonHardcodedForks[CdkErigonMainnetChainID] = originalMainnet
		}()

		// Temporarily set JovianTime to nil
		CdkErigonHardcodedForks[CdkErigonMainnetChainID] = &CdkErigonForkConfig{
			ChainID:     CdkErigonMainnetChainID,
			NetworkName: "cdkErigon-mainnet",
		}

		cfg := &Config{
			L2ChainID:  big.NewInt(CdkErigonMainnetChainID),
			JovianTime: nil, // Config also has nil
		}
		result := ApplyCdkErigonHardcodedForks(cfg)
		require.NotNil(t, result)
		assert.Nil(t, result.JovianTime)
	})
}
