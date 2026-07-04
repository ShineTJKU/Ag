require("@nomicfoundation/hardhat-toolbox");
require("dotenv").config();

function privateKeyFromEnv() {
  const value = (process.env.CHAIN_PRIVATE_KEY || process.env.BESU_PRIVATE_KEY || "").trim();
  // Only return if valid (64 hex chars after 0x prefix)
  if (value && value.length === 66 && value.startsWith("0x")) {
    return [value];
  }
  return [];
}

module.exports = {
  solidity: {
    version: "0.8.24",
    settings: {
      viaIR: true,
      optimizer: { enabled: true, runs: 200 }
    }
  },
  networks: {
    // Only configure besu if valid private key exists
    ...(privateKeyFromEnv().length > 0 ? {
      besu: {
        url: process.env.CHAIN_RPC_URL || process.env.BESU_RPC_URL || "",
        chainId: Number(process.env.CHAIN_ID || process.env.BESU_CHAIN_ID || 20261209),
        accounts: privateKeyFromEnv(),
        gasPrice: 1000000000, // 1 Gwei (must be >= baseFee)
      }
    } : {})
  }
};
