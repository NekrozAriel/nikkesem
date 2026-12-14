# nikkesem

胜利女神（国服）角色名与玩家俗称解析器，Go 实现。

另有部分功能（搜索模式）已提供浏览器端实现，放在 `js/` 目录下，方便前端网页直接使用，不需要后端；用法见下文「浏览器端 JS」。

核心库位于 `internal/nikke`，对外主要提供三个函数：

```go
// 自然语言：标注简称位置、标准官方名、置信度
func ParseNatural(text string) Result

// 纯角色名/简称：要求完整切分，逐段翻译；无法切分时返回 error
func ParseNames(text string) (Result, error)

// 搜索：把输入中所有可能命中的角色都列出来；未识别内容直接跳过，不报错
func Search(text string) SearchResult
```

角色资料集中维护在仓库内的规范数据文件 `data/characters.json`，由生成器编译进
`internal/nikke/characters_gen.go`。**运行期库不读取任何外部数据文件**；`go build` 只需要源码。

## 构建与使用

```bash
go build -o nikkesem.exe ./cmd/nikkesem

./nikkesem.exe 诺诺饼阿长怎么解
./nikkesem.exe -json 红莲黑莲帽
./nikkesem.exe -names 牡贝饼海帽
./nikkesem.exe -search 红莲d
echo 诺饼 | ./nikkesem.exe -json
```

| 选项 | 说明 |
| --- | --- |
| `-json` | 输出 JSON |
| `-names` | 纯角色名/简称模式：要求完整切分，不能有未收录字符 |
| `-search` | 搜索模式：列出输入中所有可能命中的角色，未识别内容直接跳过 |
| `-file <路径>` | 从 UTF-8 文本文件读取 |
| `-v` | 输出数据构建警告 |

## 交互测试工具

```bash
go build -o nikkesem-cli.exe ./cmd/nikkesem-cli
./nikkesem-cli.exe
```

启动后先选择模式（`1` 自然语言 / `2` 纯名称 / `3` 搜索），之后可反复输入文本、立即查看解析结果；
输入 `:m` 返回模式选择，输入 `:q` 退出。无需任何参数，适合双击运行或边补充俗称边手工验证。

自然语言示例：

```text
文本： 诺诺饼
[0,1) 诺 → 诺伊斯〔组合拆分〕 置信度 97%（很可能）
[1,2) 诺 → 诺雅〔组合拆分〕 置信度 97%（很可能）
[2,3) 饼 → 饼干〔组合拆分〕 置信度 97%（很可能）
```

纯名称模式示例：

```text
文本： 诺诺饼干
[0,1) 诺 → 诺伊斯〔组合拆分〕
[1,2) 诺 → 诺雅〔组合拆分〕
[2,4) 饼干 → 饼干〔官方名〕
```

搜索模式示例：

```text
文本： 红莲d
角色（3）：
1. 红莲 置信度 99% 命中 2 次：红莲、红
2. D 置信度 99% 命中 1 次：d
3. 红莲：暗影 置信度 70% 命中 1 次：红
```

## 搜索模式

`Search` 面向搜索框这类「只输入角色名」的场景，目标是宁可多列也不漏：

1. **最大召回**：扫描输入中任意位置、任意长度的别名与组合命中，嵌套与重叠的子串全部保留（`红莲` 既算官方名命中，也算 `红` 的首字命中），每个命中展开该别名的**全部候选**，不做最优切分、不做组队消歧。
2. **不报错**：未识别的内容直接跳过。
3. **门控**：不做自然语言的 gse 词界门控；禁用单字（见识别规则 9）仍不参与；拉丁/数字短码必须覆盖它所在的整个连续拉丁数字串——单独输入 `d` 命中，`load` 里的 `ad`、`d` 不命中。
4. **聚合**：每个角色只出现一次，`score` 是它在**所有**命中中的权重之和（出现次数越多、命中越强，得分越高），`count` 是命中次数，`surfaces` 是它命中的原文片段（去重，按出现位置排序）。
5. **置信度**：`confidence` 取该角色所有命中中**最强规则**的置信度档位，与自然语言模式同一套口径（官方名 0.99、组合 0.95、俗称 0.93、前缀/限定 0.93、超标准 0.9、首二字 0.85、属性+ 0.8、首字 0.75、变体首字/俗称首字 0.7）。它是绝对值，不随其他候选的分数变化——只命中一次首字的角色也是 75%，不会被组合叠出来的高分压成百分之几。
6. **排序**：先按 `confidence` 降序，同置信度再按 `score`（累计权重）降序，再同则沿用候选排序规则。不截断，由调用方决定展示几条。

```json
{
  "text": "诺诺饼",
  "names": ["诺雅", "诺伊斯", "饼干", "诺亚尔", "诺薇儿"],
  "chars": [
    {
      "name": "诺雅",
      "confidence": 0.95,
      "score": 44200,
      "count": 5,
      "surfaces": ["诺诺饼", "诺诺", "诺", "诺饼"]
    }
  ],
  "hits": [
    {
      "start": 0,
      "end": 3,
      "start_byte": 0,
      "end_byte": 9,
      "surface": "诺诺饼",
      "names": ["诺伊斯", "诺雅", "饼干"],
      "rules": ["组合", "组合", "组合"],
      "weight": 17000
    }
  ]
}
```

`hits` 保留逐次命中明细：`names` 与 `rules` 一一对应，`weight` 是该次命中的最高候选权重；`surface` 取原文切片，可直接配合 `start_byte`/`end_byte` 在原文上高亮。

## 浏览器端 JS

`js/` 下把搜索模式搬到了前端。开发时按顺序引入两个源文件：

```html
<script src="js/nikke-search-data.js"></script>
<script src="js/nikke-search.js"></script>
<script>
  NikkeSearch.search('诺诺饼阿长').chars.forEach(function (c) {
    console.log(c.name, c.confidence, c.count, c.surfaces.join('、'));
  });
</script>
```

线上用合并压缩后的单文件，接口完全一样：

```html
<script src="js/nikke-search.min.js"></script>
```

- `nikke-search-data.js` 是生成物（`go run ./cmd/gen-search-js`），不要手改；改了角色或俗称后重新生成，用 `go run ./cmd/gen-search-js -check` 校验产物是否过期。
- `nikke-search.min.js` 由 `go run ./cmd/minify-js` 用 esbuild 压缩合并两个源文件得到（去注释与空白、混淆局部标识符，公开名 `NIKKE_SEARCH_DATA` / `NikkeSearch` 与返回对象字段名、字符串原样保留），同样带 `-check`。
- `nikke-search.js` 无依赖，需要 ES2015+（`Map` / `Array.from` / `String.fromCodePoint`）。
- 返回结构与 Go 一致：`names`、`chars`（`name` / `confidence` / `score` / `count` / `surfaces`）、`hits`。命中位置同时给码点下标 `start`/`end` 与 UTF-16 下标 `startUTF16`/`endUTF16`（可直接 `text.slice`），`surface` 是原文切片。
- 与 Go 对拍（第三个参数给 min 产物即可对压缩版做同样的比对）：

  ```bash
  go run ./cmd/gen-search-js -dump-expect %TEMP%/nikke-expect.json -dump-norm %TEMP%/nikke-norm.json
  node cmd/gen-search-js/compare.cjs %TEMP%/nikke-expect.json %TEMP%/nikke-norm.json
  node cmd/gen-search-js/compare.cjs %TEMP%/nikke-expect.json %TEMP%/nikke-norm.json js/nikke-search.min.js
  ```

  本机没有 node 时可用 `ELECTRON_RUN_AS_NODE=1 "<Qoder CN.exe>"` 代替 `node`。对拍会比对索引、命中、角色聚合与 UTF-16 偏移；归一化只允许「不涉及任何键的码点」的引擎 Unicode 版本差异，出现会影响命中结果的差异即判失败。

## JSON 结构

```json
{
  "text": "这期用诺诺饼打",
  "mentions": [
    {
      "start": 3,
      "end": 4,
      "start_byte": 9,
      "end_byte": 12,
      "surface": "诺",
      "names": ["诺伊斯"],
      "rules": ["组合拆分"],
      "confidence": 0.97,
      "certainty": "很可能"
    }
  ]
}
```

- `start`/`end`：**字符（rune）下标**，0 开始，左闭右开。
- `start_byte`/`end_byte`：UTF-8 字节下标，便于直接切原字符串。
- `names`：标准官方名。组合类简称可能在同一段位置返回多个名字。
- `rules`：命中所用的规则来源（官方名、俗称、首字、首二字、组合拆分等）。
- `confidence`/`certainty`：仅自然语言模式输出；`0.85+` 为「很可能」，`0.65+` 为「可能」，其余「存疑」。
- 歧义未被阵容消歧时，`alternatives` 给出其他候选官方名；首选按来源优先级与出场频率加权，再按基础机体优先、可见性、稀有度、名称长度、资源顺序排序。

## 识别规则

1. 官方名，以及名称首字 / 首二字，例如 `红` → 红莲、`饼` → 饼干、`长发` → 长发公主。
2. 尾字简称已全部取消（官方名尾字、俗称尾字都不再派生）。只保留明确声明的特例：`帽` → 小红帽、`鱼` → 小美人鱼、`蛇` → 毒蛇、`糖` → 迪塞尔：冬日甜心，在 `internal/nikke/curated.go` 的 `extraAliases` 中维护。
3. 约定的特殊俗称，例如 `大猫` → 尼罗、`黑莲` → 红莲：暗影、`火糖` → 迪塞尔：冬日甜心；同一俗称对应多名角色时按出场频率决定首选（如 `草莓糖` 首选迪塞尔：冬日甜心，迪塞尔列入备选）。单字也可固定指定，例如 `娜` → 娜由塔（娜嘉通常称 `黑jk`，仅列为备选）。两字俗称的首字也可作简称（如 `白兔` → `白`）；其中 `白` 已固定指布兰儿，其余低权重首字通常需阵容体系确认。
4. 机体变体：`单字 + 原俗称`，如 `火糖 = 火 + 糖`；属性前缀（火/水/电/铁/风）由变体元素自动生成，可接基础角色的单字简称或全名，例如 `水安` / `水安克` → 安克：天真的女仆。对「单字前缀 + 基础角色全名」形式的变体俗称，会自动派生「前缀 + 基础名首字」的简称，例如 `冰梅登` 可识别为 `冰梅`。变体名含前缀词时，还支持「前缀 + 基础全名 / 基础昵称」消歧，例如 `战术艾玛` → 艾玛：战术升级、`战术银华` → 银华：战术升级、`战术贝斯蒂` → 贝斯蒂：战术升级、`冬日草莓糖` → 迪塞尔：冬日甜心、`寒冬吉萝婷` → 吉萝婷：寒冬杀手、`圣诞安妮` → 安妮：奇迹仙女；前缀与对应变体在 `internal/nikke/curated.go` 的 `variantPrefixes` 中维护。限定机体（数据字段 `limited`）自动支持「泳装 / 冬日 / 圣诞 + 原名」，原名可为全名、首字或昵称，例如 `泳装樱花` / `泳装樱` → 樱花：夏日绽放、`泳装阿` → 阿妮斯：闪耀夏日、`泳装罗` → 罗珊娜：高雅海洋、`冬日迪塞尔` / `圣诞迪塞尔` / `圣诞草莓糖` → 迪塞尔：冬日甜心。基础角色名首字也可指其变体，与基础机体首字同权，由出场频率和阵容阶段补齐决定（同频时基础机体优先），例如 5 人缺 Ⅲ 时 `阿` 判为阿妮斯：闪耀夏日，同为 Ⅲ 阶时战贝（频率 5）压过贝斯蒂（频率 2）；该推断用于 5 人阵容，或在匹配已知 3 人体系时启用，其余 3 人阵容仍取基础机体。
5. 官方组合简称：`诺饼` = 诺雅+饼干，`诺诺` = 诺伊斯+诺雅，`诺诺饼` = 诺伊斯+诺雅+饼干，`白饼` = 布兰儿+饼干，`贝饼` = 贝伊+饼干，`爱莲` = 爱丽丝+红莲：暗影，`白贝` = 布兰儿+贝斯蒂：战术升级，`米灰` = 米哈拉：羁绊锁链+灰姑娘，`尼姆` = 尼罗+牡丹（`姆` 为 `牡` 的错字，仅在组合内生效，单出无效）。
6. 连续 3 人或 5 人时，会按爆裂阶段做组队可行性加分（3 人要求有 Ⅰ、Ⅱ；5 人要求 Ⅰ、Ⅱ、Ⅲ），并禁止同队重复角色，用于消歧。已知三人体系在 `internal/nikke/curated.go` 的 `knownTeamNames` 中维护（如 `牡白贝` = 牡丹+布兰儿+贝斯蒂：战术升级、`豺白贝` = 豺狼+布兰儿+贝斯蒂：战术升级、`罗红豺` = 罗珊娜+红莲+豺狼）。
7. 超标准机体标记 `overspec` 后，自动支持 `超` + 基础名首字，例如 `超拉` → 拉毗：小红帽、`超米` → 米哈拉：羁绊锁链；后续超标准角色上线时由数据自动生效。
8. 候选排序使用角色的出场频率（1-5，越高越热门）：频率高者优先作为首选，其余进入备选。
9. 并非每个角色都能按首字简写；不存在叫法的单字（如 `伊`、`小`、`塔`、`银`、`克`、`老`、`皮`、`普`）在 `internal/nikke/curated.go` 的 `bannedSingleSurfaces` 中维护，不参与识别，全名与多字简称不受影响。

单字简称在自然语言模式下会经过 gse 分词词界门控，避免把「美丽」「承诺」「红包」「花园」识别成角色；
纯名称模式与搜索模式都不做该门控。

## 数据文件与重新生成

规范数据文件为 `data/characters.json`（UTF-8 JSON），结构为：

```json
{
  "format": "nikkesem-characters",
  "version": 1,
  "characters": [
    {
      "name": "爱丽丝",
      "rarity": "SSR",
      "class": "火力型",
      "corporation": "泰特拉",
      "element": "燃烧",
      "weapon": "狙击步枪",
      "burst": 3,
      "frequency": 5,
      "visible": true,
      "playable": true,
      "order": 191
    }
  ]
}
```

- `name`：标准官方名；`aliases`：简称与俗称，为空时可省略。
- `burst`：爆裂阶段，`1`/`2`/`3` 为对应阶段，`0` 表示可变阶段，`-1` 表示未知。
- `frequency`：出场频率 `1-5`（1 基本无人谈论，5 热门常被提及），用于候选排序。
- `overspec`：是否为超标准机体；为 `true` 时自动生成「超+基础名首字」简称（如 `超拉`、`超米`）。
- `limited`：限定类型（`夏日限定` / `冬日限定`）；夏日限定生成「泳装+原名」，冬日限定生成「冬日/圣诞+原名」，原名可以是全名、首字或昵称。
- `visible`/`playable`：是否在名单内可见、是否可游玩，用于候选排序。

数据文件只收录国服已上线角色（`visible=true`），未上线占位数据不会进入识别库。

新增角色：在 `data/characters.json` 增加完整条目（含 `name`、`aliases`、`frequency` 等字段）后重新生成。

```bash
go generate ./internal/nikke
# 等价于
go run ./cmd/gen-data -root .
```

生成器只读取 `data/characters.json`，把结果写入 `internal/nikke/characters_gen.go`。
默认俗称与组合在 `internal/nikke/curated.go`；后续补充配队思路时，在 `knownTeamNames`
中按行填入 3 或 5 个官方名即可。

运行期不读取任何数据文件，也不依赖网络。

## 目录结构

```text
cmd/gen-data/        规范数据 → 静态 Go 数据
cmd/gen-search-js/   别名索引 → 浏览器端 JS 数据（含 Go↔JS 对拍脚本）
cmd/minify-js/       两个 JS 源文件 → 合并压缩的 min.js（esbuild）
cmd/nikkesem/        命令行入口
cmd/nikkesem-cli/    交互式测试工具（选模式后循环输入）
data/                规范角色数据 characters.json
internal/nikke/      核心库（数据、别名、分词门控、切分消歧）
js/                  浏览器端搜索模式（数据 + 函数 + 合并压缩产物）
```

## 测试

```bash
go test ./...
```

## 已知限制

- `hl` 这类二字母拼音天然对应多名角色；没有 3/5 人上下文时会给出首选与备选。
- 组合简称无法拆分到单字位置时，会在同一段位置返回多个官方名。
