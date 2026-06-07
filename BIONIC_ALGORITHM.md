# Bionic Reading 算法规则完整记录

> 本文档综合了多个开源实现（text-vide、bio_read、bread、Riffling、zippy、bionify 等）反推的 Bionic Reading 算法规则，以及官方页面描述的三个参数（Fixation、Saccade、Opacity）。
>
> 整理时间：2026-06-06

---

## 目录

- [1. 核心逻辑概述](#1-核心逻辑概述)
- [2. 参数体系详解](#2-参数体系详解)
  - [Fixation（注视度）](#21-fixation注视度)
  - [Saccade（跳跃间隔）](#22-saccade跳跃间隔)
  - [Opacity（对比度）](#23-opacity对比度)
  - [Algorithm String（算法字符串）](#24-algorithm-string算法字符串)
- [3. 词级处理规则](#3-词级处理规则)
  - [3.1 跳过词（stopwords）](#31-跳过词stopwords)
  - [3.2 词长分级](#32-词长分级)
  - [3.3 加粗比例计算](#33-加粗比例计算)
  - [3.4 辅音组合保护](#34-辅音组合保护)
  - [3.5 罕见词加权](#35-罕见词加权)
- [4. 各开源实现对照](#4-各开源实现对照)
- [5. 推荐的综合算法流程](#5-推荐的综合算法流程)
- [6. 参考来源](#6-参考来源)

---

## 1. 核心逻辑概述

Bionic Reading 的核心假设是：**读者不需要看到完整的单词就能识别它**。通过加粗词首部分字母，眼睛只需注视加粗区域，大脑自动补全剩余部分。

```
输入:  Bionic Reading revises texts so that the most concise parts of words are highlighted
输出:  **Bio**nic **Rea**ding **revi**ses **te**xts **so** **tha**t **the** **mo**st **conc**ise **par**ts **o**f **wor**ds **are** **high**lighted
```

三个可调参数（来自官方）：

| 参数 | 范围 | 作用 |
|------|------|------|
| **Fixation** | 1–5 或 0–1 | 控制每个词加粗多少字母 |
| **Saccade** | 0–1 | 控制每隔几个词才加粗一次（跳跃） |
| **Opacity** | 0–1 | 控制加粗部分的视觉对比度 |

---

## 2. 参数体系详解

### 2.1 Fixation（注视度）

#### 实现方式 A：按词长查表（text-vide/bio_read 风格）

Fixation Point 取值 1–5，值越小加粗越多。每个 fixation 对应一组"词长阈值→加粗字符数"映射：

```
Fixation = 1（最多加粗）
  词长 ≥2 → 加粗 2 字符
  词长 ≥5 → 加粗 3 字符
  词长 ≥8 → 加粗 4 字符
  词长 ≥12 → 加粗 5 字符

Fixation = 3（中等）
  词长 ≥2 → 加粗 1 字符
  词长 ≥5 → 加粗 2 字符
  词长 ≥9 → 加粗 3 字符

Fixation = 5（最少加粗）
  词长 ≥5 → 加粗 1 字符
```

完整查表：

| Fixation | 阈值→加粗数 |
|----------|------------|
| 1 | `[2→2, 5→3, 8→4, 12→5]` |
| 2 | `[2→1, 4→2, 7→3, 11→4]` |
| 3 | `[2→1, 5→2, 9→3]` |
| 4 | `[3→1, 7→2]` |
| 5 | `[5→1]` |

边界规则：
- 单词长度 ≥ 阈值才应用对应的加粗数
- 最终加粗数 = min(查表结果, wordLen − 1)，确保至少留 1 个字符不加粗
- 词长 ≤ 1 的单词不加粗

#### 实现方式 B：比例公式（Gist/nftchance 风格）

```
boldLen = ceil(wordLen × (FIXATION_TOP - fixation) / FIXATION_POINTS)
```

其中 `FIXATION_TOP` 和 `FIXATION_POINTS` 是常量，fixation 越高加粗比例越低。

#### 实现方式 C：固定比例（bread 风格）

```
boldLen = floor(wordLen × boldRatio)
boldRatio 取值范围 0–1，典型值 0.4
minWordLength = 4（小于此长度的词不处理）
```

#### 实现方式 D：按词长指定比例（wc-bionic-read-help 风格）

算法字符串如 `-1 0.5 1 0.5`，每个位置依次对应词长 1/2/3/4+ 的加粗比例：

| 词长 | 比例 | 示例词 | 加粗效果 |
|------|------|--------|---------|
| 1 | -1（跳过） | a, I | 不加粗 |
| 2 | 0.5 | to, in | 加粗 50%（1 个字符） |
| 3 | 1.0 | the, and | 全部加粗 |
| 4+ | 0.5 | text, reading | 加粗 50% |

#### 推荐：组合策略

```
对每个单词 word:
  1. 如果是跳过词 → 加粗首字母 1 个  (text-vide/bio_read 做法)
  2. 否则按词长查表 (Fixation 1–5 查表法)
  3. 确保不超出 wordLen − 1
```

### 2.2 Saccade（跳跃间隔）

Saccade 控制**每隔多少个词才做一次加粗**，目的是减少视觉噪音，让加粗更稀疏。

**实现逻辑**（Riffling、fsrx）：

```
saccadeThreshold = saccade  // 取值 0–1

对每个单词的序号 i:
  // 方法 A：轮盘法
  if random() < saccadeThreshold: 处理这个词
  else: 跳过，保持原样

  // 方法 B：确定间隔法（fsrx 实现）
  interval = max(1, round((1 - saccade) × 5))
  if i % interval == 0: 处理这个词
  else: 跳过，保持原样
```

典型效果：

| Saccade 值 | 含义 | 加粗间隔 |
|------------|------|---------|
| 0 | 不跳过任何词 | 每个词都加粗 |
| 0.3 | 轻度跳跃 | 约每 3 个词加粗一个 |
| 0.5 | 中度跳跃 | 约每 2 个词加粗一个 |
| 0.8 | 高度跳跃 | 约每 5 个词加粗一个 |
| 1 | 全部跳过 | 不加粗任何词 |

**注意**：Saccade 的实现存在矛盾。在官方参数描述中，"高 saccade" 对应**更少的视觉跳跃**（窄文字列本身需要的跳跃更少），这意味着 **saccade 值越高，加粗应该越密集**。但部分开源实现将其解释为"加粗间隔"。使用前需确认语义。

### 2.3 Opacity（对比度）

Opacity 控制加粗部分的**视觉强度**——不是加不加粗，而是加粗有多明显。

**实现逻辑**：

```
// 对加粗部分应用透明度
opacity 取值 0–1

// 如果输出 HTML：
<span style="font-weight: bold; opacity: ${opacity}">加粗部分</span>
<span style="opacity: ${1 - opacity}">非加粗部分</span>

// 如果输出纯文本/终端的近似方案：
// 高 opacity → 用 **（强对比）
// 低 opacity → 用 ··（弱对比）或仅用斜体
```

| Opacity | 视觉效果 |
|---------|---------|
| 1.0 | 标准粗体（高对比） |
| 0.7 | 较淡的粗体 |
| 0.4 | 轻微加粗 |
| 0.0 | 无效果 |

### 2.4 Algorithm String（算法字符串）

多个实现（zippy、bionify、rahulkarda/bionic-reader）使用一种紧凑字符串格式：

```
格式: [skip_flag] [len1] [len2] [len3] [len4] [ratio]
例:   - 0 1 1 2 0.4
```

| 位置 | 含义 | 说明 |
|------|------|------|
| 第 1 位 | 跳过标记 | `-` = 跳过常见词 / `+` = 处理所有词 |
| 第 2 位 | 词长 1 的加粗字数 | 通常为 0（单字母词不处理） |
| 第 3 位 | 词长 2 的加粗字数 | 1 即加粗 1 个字母 |
| 第 4 位 | 词长 3 的加粗字数 |  |
| 第 5 位 | 词长 4 的加粗字数 |  |
| 第 6 位 | 词长 ≥5 的比例 | 0–1 浮点数，乘以词长得到加粗字符数 |

`- 0 1 1 2 0.4` 的含义：

| 词长 | 规则 | 示例 | 结果 |
|------|------|------|------|
| 1 | 0 | a | a |
| 2 | 1 | to, in | **t**o, **i**n |
| 3 | 1 | the, and | **t**he, **a**nd |
| 4 | 2 | text, more | **te**xt, **mo**re |
| ≥5 | 40% | reading, beautiful | **re**ading, **be**autiful |

---

## 3. 词级处理规则

### 3.1 跳过词（stopwords）

以下词（Rust bio_read 实现的完整列表）只加粗首字母，不参与普通加粗计算：

```
the, a, an, and, or, but, in, on, at, to, for, of, by, with,
about, against, between, into, through, during, before, after,
above, below, from, up, down, over, under, again, further, then,
once, here, there, when, where, why, how, all, any, both, each,
few, more, most, other, some, is, are, was, were, be, been, being,
have, has, had, having, do, does, did, doing, will, would, can,
could, shall, should, may, might, must, not, no, nor, so, very,
too, just, also, as, if, than, that, this, these, those, which,
who, whom, whose, what, it, its, he, him, his, she, her, they,
them, their, we, us, our, you, your, my, me, mine, I, am
```

处理方式：
- **text-vide / bio_read 方案**：跳过词只加粗**首字母**
- **Riffling 方案**：提供 `stopwords_behavior` 参数，可选 `strike`（删除线）/ `highlight`（高亮）/ `remove`（移除）/ `ignore`（忽略）/ `bold`（正常加粗）

#### 跳过词补充说明

有些实现（zippy/bionify 等）使用更大的跳过词表，包含：
- 所有代词（he, she, it, they, we...）
- 所有 be 动词
- 所有情态动词
- 常见介词和连词

建议按需选择跳过词表的粒度。

### 3.2 词长分级

不同实现的分级方式：

| 方式 | 说明 | 代表实现 |
|------|------|---------|
| **查表法** | 按 Fixation 1–5 查预定义表 | text-vide, bio_read |
| **比例法** | 统一按比例截取 | bread, gist |
| **分级比例法** | 按词长给不同比例 | wc-bionic-read-help |
| **算法字符串法** | 字符串配置 | zippy, bionify |

### 3.3 加粗比例计算

综合多种实现，推荐的计算逻辑：

```
function calcBoldLen(wordLen, fixation, isStopword):
    // 跳过词：只粗 1 个字母
    if isStopword: return min(1, wordLen - 1)

    // 普通词：按 Fixation 查表
    table = FIXATION_TABLE[fixation]

    boldLen = 0
    for (threshold, count) in table:
        if wordLen >= threshold: boldLen = count

    // 边界保护
    return min(boldLen, wordLen - 1)
```

### 3.4 辅音组合保护（重要！）

这是提高自然阅读体验的关键规则。以下字母组合**不应被拆开**：

```
// 常见辅音二合字母（consonant digraphs）
ch, sh, th, ph, wh, ck, gh, ng, kn, gn, wr, mb, qu

// 常见辅音串（consonant clusters，词首常见）
bl, br, cl, cr, dr, fl, fr, gl, gr, pl, pr, sc, sk, sl,
sm, sn, sp, st, str, sw, tr, tw, scr, spr, squ, thr

// 常见元音组合
ae, ai, au, ea, ee, ei, eu, ie, oa, oe, oi, oo, ou, ui
```

**应用规则**：

如果加粗截断位置恰好落在组合中间，则**前移/后移到组合边界**：

```
输入单词: "think"
查表得加粗 3 个字符: "thi"  →  但 "th" 是辅音组合
修正: 前移到组合边界 → "th"  →  **th**ink (√)

输入单词: "reading"
查表得加粗 3 个字符: "rea"  →  音节边界更好的位置
修正: "r-ea" → 元音组合 "ea" 保持完整 → **rea**ding (accept)

输入单词: "beautiful"
查表得加粗 3 个字符: "bea"  →  "ea" 是元音组合，保持
修正: 维持 → **bea**utiful

输入单词: "school"
查表得加粗 3 个字符: "sch"  →  "sch" 已经包含了 "ch"
但更好的边界是 "s-ch" → 修正为 **s**chool 或 **sch**ool
```

**优先级**：

1. 优先保持辅音二合字母完整（ch, sh, th, ph, wh 等）
2. 其次保持辅音串完整（bl, br, st, str 等）
3. 最后考虑元音组合（整体保留或整体放在前面/后面）

### 3.5 罕见词加权

Riffling 实现特有的功能：根据词频调整加粗力度。

```
// 需要一份英语词频表
if word.frequency < rare_words_max_freq:
    // 罕见词 → 多加粗几个字母
    boldLen = min(boldLen + 1, wordLen - 1)
    // 并可额外应用 rare_words_behavior（高亮/下划线/加粗）
```

典型词频来源：
- Google Books Ngram
- SUBTLEX 词频
- 英语学习者词频列表

---

## 4. 各开源实现对照

| 实现 | 语言 | Fixation | Saccade | Opacity | 跳过词 | 辅音保护 | 词频加权 | 许可证 |
|------|------|----------|---------|---------|--------|---------|---------|--------|
| **text-vide** | TypeScript | 1–5 查表 | ✗ | ✗ | 首字母 | ✗ | ✗ | MIT |
| **bio_read** | Rust | 1–5 查表 | ✗ | ✗ | 首字母 + 完整词表 | ✗ | ✗ | MIT |
| **bread** | JS (userscript) | 比例 0–1 | ✗ | ✗ | ✗ | ✗ | ✗ | MIT |
| **Riffling** | Python | 比例 0–1 | 比例 0–1 | 比例 0–1 | 完整 + 多种行为 | ✗ | ✓ | ? |
| **zippy** | Python | 算法字符串 | ✗ | ✗ | 算法字符串控制 | ✗ | ✗ | ? |
| **bionify** | JS | 算法字符串 | ✗ | ✗ | 算法字符串控制 | ✗ | ✗ | ? |
| **bireader** | Go | 比例 | ? | ? | ✗ | ✗ | ✗ | ? |
| **fsrx** | Go | 三级（低/中/高） | 三级 | ✗ | ✗ | ✗ | ✗ | ? |
| **wc-bionic-read-help** | JS (Web Component) | 分级比例 | ✗ | ✗ | ✗ | ✗ | ✗ | ? |
| **Alfred Workflow** | AppleScript | 算法字符串 | ✗ | ✗ | ✗ | ✗ | ✗ | ? |

**结论**：截至 2026 年 6 月，**没有一个开源实现完整覆盖**官方 Bionic Reading 的全部规则，特别是：
- 辅音组合保护（没有任何实现处理）
- 词频自适应（仅 Riffling 部分支持）
- 音节边界感知（没有任何实现处理）
- 三者合一（没有任何实现处理）

---

## 5. 推荐的综合算法流程

```
function bionify(text, options):
    // options:
    //   fixation = 1..5    // 注视度，默认 1
    //   saccade = 0..1     // 跳跃间隔，默认 0
    //   skipStopwords = true
    
    1. 将 text 按单词边界拆分为 tokens
    2. 对每个 token:
       if 不是单词（标点/空格等）: 保持原样
       if 单词长度 ≤ 1: 保持原样
       
       // 阶段一：跳过词处理
       if token in stopwords && skipStopwords:
           boldLen = 1
       
       // 阶段二：查表计算基础加粗长度
       else:
           boldLen = lookupFixation(token.length, fixation)
       
       // 阶段三：词频加权（可选）
       if wordFreq(token) < threshold:
           boldLen = min(boldLen + 1, token.length - 1)
       
       // 阶段四：辅音组合边界修正
       correctedBoundary = findNaturalBoundary(token, boldLen)
       if correctedBoundary != -1:
           boldLen = correctedBoundary
       
       // 阶段五：Saccade 跳跃（可选）
       if saccade > 0 && shouldSkip(tokenIndex, saccade):
           不处理，保持原样
           continue
       
       // 阶段六：应用 Opacity 输出
       boldPart = token[0:boldLen]
       restPart = token[boldLen:]
       输出 formatBold(boldPart, restPart, opacity)
```

### 音节边界感知的补充

如果要实现真正自然的扫读效果，还可以引入**音节边界感知**：

```
英语基本音节规则（简化版）：
  1. 每个音节包含一个元音
  2. VCV 模式：元音-辅音-元音 → 在 V-C 之间切分（如 "pa-per"）
  3. VCCV 模式：元音-辅音-辅音-元音 → 在 CC 之间切分（如 "let-ter"）
  4. 以 -le 结尾 → 前一个辅音归属到最后一个音节（如 "ta-ble"）

修正逻辑：
  如果查表得出的 boldLen 跨越了一个音节边界 → 前移到音节边界
  
  例: "reading" = "read" + "ing"
  查表得 boldLen = 3 → "rea"
  音节边界在 "read" 之后 → 修正为 boldLen = 4 → "read"
  最终: **read**ing
```

---

## 6. 参考来源

| 来源 | 说明 |
|------|------|
| [bionic-reading.com/br-method/](https://bionic-reading.com/br-method/) | 官方页面，三个参数描述 |
| text-vide (npm) | 最流行的 TypeScript 实现，Fixation 1–5 |
| bio_read (crates.io) | Rust 实现，含完整的跳过词表 |
| bread (GitHub: ltguillaume/bread) | 用户脚本，boldRatio 模式 |
| Riffling (GitHub: Jwuthri/Riffling) | Python 实现，Fixation + Saccade + Opacity + 词频 |
| zippy/bionify (GitHub) | 算法字符串格式 `- 0 1 1 2 0.4` |
| fsrx (GitHub: avalonwest/fsrx) | Go 终端阅读器，三级参数 |
| Gist: 381e35/05ee244b... | 比例公式 + saccade 逻辑 |
| GitHub: rahulkarda/bionic-reader | Chrome 扩展，算法字符串 |

---

*本文档基于对各开源实现的逆向分析以及对官方页面的描述整理而成。原始 Bionic Reading 算法（Renato Casutt）的详细实现是闭源的，本文档尽可能还原了其设计意图。*
