const { ethers } = require("ethers");

// 从私钥派生地址
const privateKey = process.argv[2] || "0x" + "cade718ebeee57f45196f2c9d8948815e472808c63bb8eb805e5b75ed67d14be";
const wallet = new ethers.Wallet(privateKey);

console.log("Private Key:", privateKey);
console.log("Address:   ", wallet.address);
console.log("");
console.log("Add this address to genesis.json alloc:");
console.log(JSON.stringify({
  [wallet.address]: {
    balance: "0x3635C9ADC5DEA00000" // 1000 ETH
  }
}, null, 2));
