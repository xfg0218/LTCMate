// start.sh 以 nohup 后台方式拉起 vite，但 Node 启动时会把 SIGHUP 复位为默认处理
// （macOS 下 nohup 设置的 SIG_IGN 对 node 不生效），启动方会话结束时内核下发的
// SIGHUP 会直接杀掉 dev server。通过 NODE_OPTIONS=--require 预载本文件忽略 SIGHUP。
process.on('SIGHUP', () => {})
