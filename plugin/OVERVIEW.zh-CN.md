# Paseo 桌宠

把 Paseo agent 的状态显示在 Windows 原生桌宠上。agent 工作中、等待你确认、完成或失败时，桌宠会切换动画，并为每个 agent 多开一只小桌宠。

## 工作方式

插件跟踪 Paseo daemon 上的 agent 事件，把简短的状态摘要发送到桌宠的 `http://127.0.0.1:47321`。桌宠没开时插件什么也不做，agent 照常运行。后台 agent 不会被跟踪。

## 安装前准备

- Windows 10 或 11，Paseo 0.20.3 以上。
- 桌宠是独立程序 `pets.exe`，不包含在本插件里。请用 Go 1.27.4 以上，从[仓库](https://github.com/kaze-as/paseo-pets)的 `pet/` 目录编译，步骤见 [README](https://github.com/kaze-as/paseo-pets#readme)。
- 在 daemon 所在的电脑上，把环境变量 `PETS_EXE` 设为 `pets.exe` 的完整路径。没设置时，插件会到 Paseo `config.json` 里列出的各个插件路径旁边找 `pet\pets.exe`。
- 可选：桌宠监听其他地址时，设置 `PETS_URL`。

## 功能

- 侧边栏底部和命令面板里的「启动桌宠」会在 daemon 电脑上启动 `pets.exe`。桌宠已经开着时不会重开；插件停止时桌宠也不会跟着关闭。
- 同时有多个 agent 时，主桌宠显示最紧急的状态：等待确认，其次是工作中，再其次是最近一次完成或失败。
- 额度：桌宠可以在对话气泡里显示各服务商的用量，并随用量变化播放动画。

## 数据访问

插件只把数据发送给本机上的桌宠：

- 整体状态，以及每个前台 agent 的状态（以 agent ID 标识）。不发送 agent 标题、提示词或输出。
- 从 Paseo 读取的服务商用量，最多每 5 分钟读一次，每轮结束后也会更新：服务商名称、方案、已用百分比和重置时间。

为了找到 `pets.exe`，插件会读取 Paseo `config.json` 里的插件路径，不读取其他内容。

桌宠本身有几项可选功能会连接其他服务：通过 Claude Code CLI 或 OpenAI 格式 API 聊天、微软 Edge 语音朗读，以及通过 ipwho.is 和 Open-Meteo 查天气。README 说明了每项会发送什么、怎么关闭。

## 限制

- 只支持 Windows。
- 只跟踪插件启动之后的事件。插件重新加载时已在运行的 agent，要等下一轮才会显示。
- 插件文字跟随 Paseo 的界面语言：英文、简体中文或繁体中文。桌宠程序本身的菜单和设置是繁体中文。
