const path = require('path');

module.exports = {
  devServer: {
    static: {
      directory: path.join(__dirname, 'build/contracts'),
      publicPath: '/contracts'
    },
    // 添加代理配置解决跨域问题
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
}