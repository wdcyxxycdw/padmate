# 在 macOS 上通过 USB 使用 Switch 2 Pro 手柄

用 USB 数据线接入 Nintendo Switch 2 Pro 手柄（057e:2069）。Mac 守护进程用 IOKit 读取该型号。运行守护进程后用 `padmatectl monitor` 查看，直接读取 SDL 的模式不加载此适配。范围不含蓝牙、音频、震动和初代 Switch Pro。

接收器先匹配 USB 厂商和产品，再核对端口、接口 1、厂商专用类型和批量输出端点 2。仅当手柄尚未主动报告时发送一条固定的有线初始化命令。不独占 HID 接口，不配对，不写闪存，不改系统设置。[USB 协议记录](https://switch2brew.org/wiki/Pro_Controller)介绍了命令接口。按键位置和摇杆范围通过实物报告核对。

09 报告包含 21 个按键位和两个摇杆。面键按物理位置映射。ZL/ZR 是数字扳机轴，GR/GL 分别为 paddle1/paddle2，截屏为 misc1，C 为 misc2。摇杆中心和量程为估算值。设备标识跟随 USB 端口。拔线或连续 300 毫秒未收到输入时移除设备并释放映射，恢复输入后分配新的实例编号。
