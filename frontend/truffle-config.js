module.exports = {
  networks: {
    development: {
      host: "127.0.0.1",
      port: 7545,       // Ganache默认端口
      network_id: "*"   // 匹配任何network id
    }
  },
  compilers: {
    solc: {
      version: "0.8.0"  // 与合约中指定的版本一致
    }
  }
};