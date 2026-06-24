# 插图生成提示词

> 以下提示词可用于 Midjourney / DALL-E / Stable Diffusion 等 AI 图像生成工具。
> 部分提示词包含 `--ar 16:9` 等参数，使用 Midjourney 时保留，其他工具可适配修改。
> 风格建议：简洁扁平风（flat illustration），适合技术文档排版。

---

## 1. 痛点总览 — §1.1 为什么现在要做自动化测试？

**位置**：痛点表格之后

**Prompt**：

```
A developer sitting at a desk with a panicked expression, surrounded by scattered Postman screenshots, a clock showing late night, and tangled lines connecting code changes to a broken server. Flat illustration style, clean lines, blue-gray color palette, suitable for a technical presentation. --ar 16:9
```

**说明**：表现手工测试的五个痛点——蝴蝶效应、前置基建、漏测死局、冒烟测试、回归加班。一张图概括"为什么需要自动化"。

---

## 2. Ginkgo 三个关键优势 — §1.2 选型逻辑

**位置**：三个关键理由之后

**Prompt**：

```
Three connected panels in flat illustration style. Left panel: a person filling out a form/table (labeled "填表格"). Middle panel: nested boxes inside each other, showing a tree structure (labeled "嵌套"). Right panel: a funnel with colored tags being sorted into groups (labeled "标签"). Clean modern design, blue and green accent colors, white background, suitable for developer documentation. --ar 16:9
```

**说明**：三块对应三个理由——DescribeTable 填表格、Describe/Context 嵌套、Label 标签。

---

## 3. 人搭框架 AI 生成用例 — §1.3

**位置**：§1.3 末尾

**Prompt**：

```
Two silhouettes facing each other. Left person (human) is drawing a scaffold/framework structure with simple lines. Right robot/AI icon is filling in the details inside the scaffold with small cubes. Between them a shield icon labeled "compiler check". Flat illustration, warm colors on human side, cool blue on AI side, minimal and clean for technical documentation. --ar 16:9
```

**说明**：人搭框架（DescribeTable 结构），AI 填充数据（Entry），编译器做类型兜底。

---

## 4. 四类块执行顺序 — §2.1 核心骨架

**位置**：四类块表格之后

**Prompt**：

```
A vertical execution flow diagram showing the Ginkgo test lifecycle. Four labeled sections stacked vertically: top "Describe" (container), second "BeforeEach" (setup hook with arrow pointing down), third "It" (test body), fourth "AfterEach" (cleanup hook with arrow pointing up). Nested layers shown as indented boxes. Clean flat design, blue and green colors, arrows showing execution order: outer BeforeEach → inner BeforeEach → It → inner AfterEach → outer AfterEach. Suitable for developer documentation, white background. --ar 16:9
```

**说明**：可视化 Describe → BeforeEach → It → AfterEach 的嵌套执行顺序。这是新手最容易混淆的地方，图比文字直观得多。

---

## 5. DescribeTable 概念 — §2.2 数据驱动

**位置**：§2.2 末尾

**Prompt**：

```
A spreadsheet/table transforming into running test code. Left side: a table with rows labeled "测试场景", columns labeled "输入参数" and "期望结果". Right side: the same rows becoming lines of code (Entry lines). Arrow connecting the table to the code. Flat illustration, clean white background, blue accent color, showing the concept of "填表格 = 写测试". Suitable for technical documentation. --ar 16:9
```

**说明**：表现 DescribeTable 的核心概念——"填表格替代写流程"，每一行 Entry 就是一条测试用例。

---

## 6. 测试分层架构 — §4.1 推荐分层架构

**位置**：分层架构之后

**Prompt**：

```
A three-layer stacked architecture diagram for a test project. Top layer labeled "测试用例层" with folder icons: channel_test.go, node_test.go. Middle layer labeled "框架层" with icons for client, fixture, matcher. Bottom layer labeled "数据层" with database icon. Arrows showing dependency direction: test cases use framework, framework uses data. Clean flat design, modern blue and gray palette, white background, suitable for developer documentation. --ar 16:9
```

**说明**：把文字版的目录树变成可视化的三层架构图，一目了然。

---

## 7. 终极愿景 — 末尾

**位置**：终极愿景之后

**Prompt**：

```
A circular automated workflow diagram. Starting from "proto 契约定义" (top) → "测试场景清单 (Markdown)" (right) → "AI 自动生成 DescribeTable" (bottom) → "ginkgo run 全绿上线" (left) → back to proto. A robot arm moving between the stages. Flat illustration style, green checkmarks, clean blue background, arrows showing the closed loop. No text needed except the labels in Chinese: 契约定义, 场景清单, AI生成, ginkgo运行. Suitable for technical documentation. --ar 16:9
```

**说明**：对应 README 里的 ASCII 愿景图，可视化自动化闭环的四个环节。
