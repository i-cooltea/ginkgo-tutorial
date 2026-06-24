# AI 配置文件

> 存放与 AI 生成测试相关的 Prompt 模板、Skill 定义和自动化配置。

## 目录结构

```
ai/
├── README.md              # 本文件
├── prompts/               # 可复用的 Prompt 模板
│   ├── new-test.md        # 新功能生成测试用例
│   ├── coverage.md        # 补充遗漏的测试用例
│   └── regression.md      # 为改动生成回归测试
└── skills/                # Claude Code Skill 定义
    └── gen-test.md        # 一键生成测试用例
```

## 使用方式

### Prompt 模板

直接复制 `prompts/` 下的 markdown 文件内容，粘贴给 AI 即可。
模板中的 `<...>` 占位符替换为你的实际代码。

### Skill（需 Claude Code 环境）

参考 `skills/gen-test.md` 中的说明注册自定义命令。
注册后可在终端直接调用 `/gen-test`，无需切换窗口。
