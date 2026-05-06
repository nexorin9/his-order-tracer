# 医嘱操作溯源Git-Diff工具

读取HIS操作日志，将医嘱变更建模为版本图，用类似git diff的文本可视化展示「谁在什么时间因为什么改了谁的哪条医嘱」。支持按患者/医生/时间范围查询，输出操作链报告，大幅降低纠纷溯源时间。

## 功能特性

- **日志解析**：支持东软HIS、卫宁HIS等多种日志格式，通过适配器机制轻松扩展
- **版本图建模**：将医嘱变更建模为有向图，支持版本分叉和合并
- **类Git Diff展示**：类似git diff的文本可视化，支持树状视图和字段级差异
- **多维查询**：支持按患者ID、医生ID、医嘱ID、时间范围查询操作记录
- **患者医嘱链**：生成患者在院期间完整的医嘱操作链
- **CLI交互**：提供命令行工具，支持交互式浏览、分页、筛选
- **REST API**：提供HTTP API接口，便于集成到现有系统

## 技术栈

- **语言**：Golang
- **数据库**：SQLite
- **CLI框架**：Cobra / urfave/cli
- **API框架**：Gin / Chi

## 项目结构

```
his-order-tracer/
├── cmd/
│   ├── cli/          # CLI入口
│   └── api/          # API入口
├── internal/
│   ├── adapter/      # 日志适配器
│   ├── engine/       # 版本图引擎
│   ├── diff/         # Diff可视化
│   ├── storage/      # SQLite存储
│   └── api/          # API handlers
├── pkg/
│   ├── models/       # 数据模型
│   └── utils/        # 工具函数
├── README.md
└── .gitignore
```

## 安装

### 方式一：go install

```bash
go install github.com/your-name/his-order-tracer@latest
```

### 方式二：源码编译

```bash
git clone https://github.com/your-name/his-order-tracer.git
cd his-order-tracer
go build -o his-order-tracer ./cmd/cli
```

## 使用方法

### 导入HIS日志

```bash
his-order-tracer import --source-type neusoft --file-path ./logs/his.log
```

### 查询操作记录

```bash
# 按患者ID查询
his-order-tracer query --patient-id P12345

# 按医生ID查询
his-order-tracer query --doctor-id D001 --from 2026-01-01 --to 2026-12-31

# 按医嘱ID查询
his-order-tracer query --order-id ORD20260506001
```

### 交互式浏览

```bash
his-order-tracer browse
```

### 导出结果

```bash
his-order-tracer export --query-result-id QR001 --format markdown --output-file report.md
```

## API接口

| 端点 | 方法 | 说明 |
|------|------|------|
| /api/v1/query | GET | 查询操作记录 |
| /api/v1/orders/:id/diff | GET | 获取医嘱版本对比 |
| /api/v1/export | GET | 导出查询结果 |
| /api/v1/health | GET | 健康检查 |

## 开发

### 添加新的HIS适配器

1. 实现 `internal/adapter/parser.go` 中的 `Parser` 接口
2. 注册到 `internal/adapter/registry.go`
3. 添加示例测试数据到 `internal/adapter/testdata/`

### 运行测试

```bash
go test ./...
```

## License

MIT

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |