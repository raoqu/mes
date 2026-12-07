# MES/ERP 编号生成系统（Golang）

一个面向 MES / ERP 场景的通用编号生成服务，支持通过模板灵活配置业务编号（如工单号、设备号、批次号等）。

---

## 一、设计目标

本项目的设计目标是构建一个：

### 1. 高灵活性
- 支持通过模板配置不同业务编号规则
- 可自由组合前缀、日期、业务参数、sequence
- 适配多种业务场景（工单、设备、批次等）

### 2. 高性能
- 使用 **内存号段缓存** 减少数据库访问
- 支持批量生成编号
- 适用于高并发编号生成场景

### 3. 高可扩展性
- 支持多业务类型独立配置规则
- 支持 sequence 步长按业务配置
- 支持按日 / 月 / 年自动重置编号
- 方便扩展多维度编号（如按设备、车间分组）

### 4. 高可靠性
- 保证编号 **唯一、不重复**
- 多实例下通过数据库锁保证 sequence 安全
- 允许跳号但不允许冲突（符合 ERP 常见策略）

### 5. 易集成
- 基于 Golang + GORM 实现
- 结构清晰，可直接嵌入业务系统
- 适合扩展为 HTTP / RPC 服务

---

## 二、Features

### 1. 模板驱动编号生成

支持通过模板定义编号规则，例如：

```text
GD{yyMMdd}-{03$machine}_{05seq}
````

生成示例：

```text
GD260331-012_00102
```

---

### 2. 支持丰富的模板语法

* 固定前缀
  `GD`、`DEV`、`LOT`

* 日期变量
  `{yyMMdd}`、`{yyyyMMddHHmmss}`

* 业务参数（自动补零）
  `{03$machine}` → `012`

* sequence（自动补零）
  `{05seq}` → `00102`

---

### 3. 多业务类型支持

支持为不同业务定义独立规则：

* 工单（work_order）
* 设备（device）
* 批次（batch）
* 入库单 / 出库单

---

### 4. sequence 配置能力

每个 sequence 支持：

* 自定义步长（step）
* 最小值 / 最大值
* 独立名称（seq_name）
* 不同业务共享或隔离

---

### 5. 自动重置机制

支持按周期自动重置编号：

* `none`：不重置
* `day`：每日重置
* `month`：每月重置
* `year`：每年重置

---

### 6. 高性能号段缓存

* 数据库按“号段”分配 sequence
* 内存缓存号段，减少数据库压力
* 显著提升高并发场景性能

---

### 7. 批量编号生成

* 支持一次生成多个编号
* 避免频繁调用 sequence
* 适合批量建单、导入等场景

---

### 8. 并发安全

* 单实例：内存锁控制
* 多实例：数据库行锁控制
* 保证 sequence 分配不冲突

---

### 9. 可扩展设计

可扩展能力包括：

* 按设备 / 车间拆分 sequence
* 编号规则后台管理
* 编号测试功能
* 模板预览能力
* API 服务化（HTTP / RPC）

---

## 三、典型应用示例

### 工单编号

```text
GD{yyMMdd}-{03$machine}_{05seq}
```

→ `GD260331-012_00102`

---

### 设备编号

```text
DEV-{03$workshop}-{06seq}
```

→ `DEV-001-000123`

---

### 批次编号

```text
LOT{yyyyMMdd}{02$shift}{05seq}
```

→ `LOT202603310100231`

---

## 四、设计原则

* 编号 **允许跳号，不允许重复**
* 编号规则与业务解耦
* sequence 与模板解耦
* 配置优于硬编码
* 面向 MES / ERP 实际业务场景设计

---

## 五、适用场景

* MES 系统
* ERP 系统
* 工业生产系统
* IoT / SCADA 数据编号
* 任何需要“可配置业务编号”的系统

---

## 六、说明

本项目为后端核心能力示例，可作为：

* 独立模块集成进业务系统
* 编号服务的基础实现
* 后续扩展为微服务

## 七、配置

~/.mes/config.yaml

```yaml
mysql:
  dsn: root:123456@tcp(127.0.0.1:3306)/mes_demo?charset=utf8mb4&parseTime=True&loc=Local
```

## 八、HTTP API 接口

系统基于 Gin 框架提供 RESTful API，支持业务类型管理和编号生成。

### 基础信息

- 服务地址：`http://localhost:8080`
- API 前缀：`/api/v1`

### 业务类型管理接口

#### 1. 注册业务类型

**POST** `/api/v1/business/register`

注册一个新的业务编码类型。

**请求体：**

```json
{
  "biz_type": "work_order",
  "biz_name": "工单编号",
  "template": "GD{yyMMdd}-{03$machine}_{05seq}",
  "seq_name": "work_order_seq",
  "reset_cycle": "day",
  "remark": "工单按天递增",
  "vars": {
    "machine": 12
  }
}
```

**字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| biz_type | string | 是 | 业务类型标识，唯一 |
| biz_name | string | 是 | 业务类型名称 |
| template | string | 是 | 编号模板 |
| seq_name | string | 是 | sequence 名称 |
| reset_cycle | string | 是 | 重置周期：none/day/month/year |
| remark | string | 否 | 备注说明 |
| vars | object | 否 | 默认变量值 |

**响应：**

```json
{
  "message": "registered",
  "biz_type": "work_order"
}
```

#### 2. 查询业务类型列表

**GET** `/api/v1/business/list`

获取所有已注册的业务类型。

**响应：**

```json
[
  {
    "biz_type": "work_order",
    "biz_name": "工单编号",
    "template": "GD{yyMMdd}-{03$machine}_{05seq}",
    "seq_name": "work_order_seq",
    "reset_cycle": "day",
    "remark": "工单按天递增",
    "vars": {
      "machine": 12
    }
  }
]
```

#### 3. 查询单个业务类型

**GET** `/api/v1/business/{type}`

获取指定业务类型的详细信息。

**路径参数：**

- `type`: 业务类型标识

**响应：**

```json
{
  "biz_type": "work_order",
  "biz_name": "工单编号",
  "template": "GD{yyMMdd}-{03$machine}_{05seq}",
  "seq_name": "work_order_seq",
  "reset_cycle": "day",
  "remark": "工单按天递增",
  "vars": {
    "machine": 12
  }
}
```

### 编号生成接口

#### 4. 生成编号

**POST** `/api/v1/code/generate`

生成业务编号，支持单条和批量生成。

**请求体：**

```json
{
  "biz_type": "work_order",
  "vars": {
    "machine": 12
  },
  "count": 5,
  "time": "2026-03-31T10:30:00+08:00"
}
```

**字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| biz_type | string | 是 | 业务类型 |
| vars | object | 否 | 模板变量值 |
| count | int | 否 | 生成数量（默认1） |
| time | string | 否 | 指定时间（ISO8601格式） |

**响应：**

```json
{
  "codes": [
    "GD260331-012_00102",
    "GD260331-012_00103",
    "GD260331-012_00104",
    "GD260331-012_00105",
    "GD260331-012_00106"
  ]
}
```

#### 5. 测试生成编号

**POST** `/api/v1/code/test`

测试生成编号，返回更详细的信息，用于调试模板。

**请求体：**

与 `/api/v1/code/generate` 相同。

**响应：**

```json
{
  "test": true,
  "biz_type": "work_order",
  "template": "GD{yyMMdd}-{03$machine}_{05seq}",
  "vars": {
    "machine": 12
  },
  "time": "2026-03-31T10:30:00+08:00",
  "codes": [
    "GD260331-012_00102"
  ],
  "count": 1
}
```

### 完整示例

#### 注册工单编号规则

```bash
curl -X POST http://localhost:8080/api/v1/business/register \
  -H "Content-Type: application/json" \
  -d '{
    "biz_type": "work_order",
    "biz_name": "工单编号",
    "template": "GD{yyMMdd}-{03$machine}_{05seq}",
    "seq_name": "work_order_seq",
    "reset_cycle": "day",
    "remark": "工单按天递增"
  }'
```

#### 生成工单编号

```bash
curl -X POST http://localhost:8080/api/v1/code/generate \
  -H "Content-Type: application/json" \
  -d '{
    "biz_type": "work_order",
    "vars": {
      "machine": 12
    },
    "count": 3
  }'
```

#### 测试模板

```bash
curl -X POST http://localhost:8080/api/v1/code/test \
  -H "Content-Type: application/json" \
  -d '{
    "biz_type": "work_order",
    "vars": {
      "machine": 5
    }
  }'
```

## 九、Biz 包接口说明

biz 包提供业务类型注册接口，允许业务通过简单接口自主决定业务类型的注册和生成。

### BusinessType 接口

```go
type BusinessType interface {
    BizType() string
    BizName() string
    Template() string
    SeqName() string
    ResetCycle() string
    Remark() string
    Vars() map[string]any
}
```

### 快速实现

使用 `SimpleBusiness` 结构体快速创建业务类型：

```go
workOrder := biz.NewSimpleBusiness(
    "work_order",                           // biz_type
    "工单编号",                              // biz_name
    "GD{yyMMdd}-{03$machine}_{05seq}",     // template
    "work_order_seq",                       // seq_name
    "day",                                  // reset_cycle
    "工单按天递增",                          // remark
    map[string]any{"machine": 12},          // vars
)

registry := biz.NewRegistry(svc)
registry.Register(workOrder)
registry.EnsureDefaults(ctx)
```

### 自定义实现

也可以自定义实现 `BusinessType` 接口：

```go
type MyBusiness struct {
    code string
    name string
}

func (m *MyBusiness) BizType() string    { return "my_biz" }
func (m *MyBusiness) BizName() string      { return m.name }
func (m *MyBusiness) Template() string   { return "MY{yyyyMMdd}_{04seq}" }
func (m *MyBusiness) SeqName() string      { return "my_seq" }
func (m *MyBusiness) ResetCycle() string { return "month" }
func (m *MyBusiness) Remark() string     { return "" }
func (m *MyBusiness) Vars() map[string]any { return nil }

registry.Register(&MyBusiness{code: "001", name: "我的业务"})
```