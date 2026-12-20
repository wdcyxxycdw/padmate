# macOS 桌面预览版

Electron 编辑器启动 Go 守护进程，由 SDL 读取普通手柄。配置、宏、映射引擎和输出仲裁与 Windows 共用。键盘、指针与滚轮由 CoreGraphics 输出。快捷键中的 Win 对应 Command，Alt 对应 Option。录制仅接收当前编辑窗口的按键。系统保留的组合键可能需要手动输入。

## 在 Mac 上构建

安装 Xcode 命令行工具、符合 daemon/go.mod 的 Go、Node 和 npm。在项目根目录执行 `(cd app && npm ci)`，再执行 `app/scripts/build-mac.sh --dev` 进入演练模式。脚本挂载前会校验 SDL 3.4.16 磁盘映像。

本机构建运行 `PADMATE_SIGN_IDENTITY="你的代码签名身份" app/scripts/build-mac.sh`。每次使用同一张钥匙串证书，默认名称为 Padmate Local Development。把 dist/macos 下的 Padmate.app 放到固定位置。此包供本机使用，未经公证，不自动更新。

安装版会启用输出。首次运行时允许辅助功能，必要时重启应用。关闭编辑器后映射继续工作。要停止服务，关闭编辑器后执行 `~/Applications/Padmate.app/Contents/Resources/bin/padmatectl quit`，按实际安装位置调整路径。

## 验证与范围

运行 `(cd daemon && go test ./... && go vet ./...)` 和 `(cd app && npm run typecheck && npm test -- --exclude '**/updater-electron.test.ts')`。排除的套件针对 Windows 安装包更新源。在演练模式下检查热插拔、双摇杆、扳机、绑定和配置切换。实际使用配置前检查拔线、暂停、锁屏和唤醒时是否释放按键。

在菜单栏的 Padmate 中可以暂停、恢复、释放按键和退出服务。应用选择器读取应用包，按可执行文件名匹配。安装版可向系统申请登录时启动。预览版不使用 Windows 安装器和更新源。Joy-Con 2 蓝牙传输和光学位移分别提交。普通 SDL 手柄能用并不代表 Switch 2 Pro 已适配。

## 快捷键与拖动

如果其他应用已占用快捷键，打开手柄按键的快捷键编辑器，点「手动设置快捷键」。例如勾选 Option，选择「左 Option」，主键选 V，再点「应用快捷键」。左、右 Option 分别保存为 LAlt 和 RAlt。按一次开始、再按一次停止的语音输入选「单次」，按住说话选「同步」。部分应用可能忽略模拟按键，请切到 Padmate 以外的应用验证。

要拖动，选择鼠标左键和「按住拖动」。按住映射的手柄键，推动已设为鼠标移动的摇杆，松开手柄键即可放下。
