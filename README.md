# llm-cli-demo

这是一个 Go 命令行小程序，用来调用智谱 GLM 的 OpenAI 兼容 Chat Completions API。

---

## 运行前准备

先在 PowerShell 设置 API Key：

```powershell
# 只对当前 PowerShell 窗口生效
$env:ZAI_API_KEY="你的智谱API_KEY"
```

可选：指定模型名。

```powershell
# 不设置时默认使用 glm-5.2
$env:GLM_MODEL="glm-5.2"
```

---

## 运行

```powershell
# 把问题作为命令行参数传进去
go run . "你好，用一句话介绍你自己"
```

---

## 当前进度

- 已完成：第一步，非流式调用
- 下一步：改造成多轮对话 CLI
