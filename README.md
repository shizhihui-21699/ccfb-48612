# 归类核验服务

报关行归类员碰上新商品不用翻半天税则:录入商品的**材质、用途、加工程度**,
模型给出一条推到某个税号的理由链,服务**逐步核验**每一步引用的注释站不站得住,
最后由归类员点头定案。

行里机子连不上外头:税则库与模型回话清单全部内嵌在二进制里,无任何外部依赖。
模型眼下由一份写好的回话清单(`internal/model/script.json`)扮演,真模型就位后
只需实现同样的 `Propose` 接口即可替换。

## 核验规则

| 规则 | 含义 |
|---|---|
| 章注排除 | 章注写明排除该商品的,候选直接出局 |
| 具体列名优先 | 具体列名压过一般列名(归类总规则三(一)) |
| 基本特征 | 成套货按构成基本特征的部件归类(总规则三(二)) |
| 从后归类 | 几个税号都说得通时取靠后的(总规则三(三)) |

某一步被驳回,服务记下截至该步的路径,退回上一步**换条路再推**;
模型无路可走或屡推不过,**拿不准按常见做法来**(常见做法表 `practice`),
仍不行则转人工。无论哪条路径,结论都要归类员点头才算定案。

## 目录

```
cmd/classifier/        入口(-demo 跑示例,默认起 HTTP 服务)
internal/chain/        商品、理由链、推理步骤等核心类型
internal/tariff/       离线税则库(品目、章注、常见做法表,内嵌 tariff.json)
internal/model/        回话清单扮演的模型桩(内嵌 script.json)
internal/verify/       逐步核验器(上表四条规则)
internal/engine/       主流程:提议-核验-驳回回溯-点头,案件存储
internal/api/          HTTP 接口
```

## 运行

```sh
go test ./...          # 跑测试
go run ./cmd/classifier -demo          # 看一遍完整流程(含驳回回溯)
go run ./cmd/classifier -addr :8080    # 起服务
```

## HTTP 接口

- `POST /api/classify` — 录入商品,跑归类核验。请求体:
  `{"name":"棉制针织男衬衫","material":"棉","use":"衬衫","processing":"针织"}`
  (成套货加 `"is_set":true,"essential":"茶壶"`)
- `GET /api/cases` / `GET /api/cases/{id}` — 查案件(含每次尝试与逐步核验结论)
- `POST /api/cases/{id}/approve` — 归类员点头,定案
- `POST /api/cases/{id}/reject` — 归类员不点头,退回换路重推

## 扩数据

- 税则库:往 `internal/tariff/tariff.json` 里加品目、章注(`excludes` 为排除关键词)、常见做法
- 模型回话:往 `internal/model/script.json` 里按商品名追加候选理由链,
  每步注明 `rule`(五种规则类型之一)、`citation`、`candidates`、`chosen`
