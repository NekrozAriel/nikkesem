'use strict';

// Go↔JS 对拍：把 js/ 下两个文件按 <script> 顺序求值，再与生成器导出的期望逐字段比对。
// 用法：node compare.cjs <expect.json> <norm.json>

const fs = require('fs');
const path = require('path');
const vm = require('vm');

const repoRoot = path.resolve(__dirname, '..', '..');
const dataSrc = fs.readFileSync(path.join(repoRoot, 'js', 'nikke-search-data.js'), 'utf8');
const libSrc = fs.readFileSync(path.join(repoRoot, 'js', 'nikke-search.js'), 'utf8');

// runInThisContext 等价于浏览器里的经典 <script>：顶层 var 落到全局，按引入顺序求值。
// 给了第三个参数时改为只加载那一个合并产物（min.js）。
const bundlePath = process.argv[4];
if (bundlePath) {
  vm.runInThisContext(fs.readFileSync(bundlePath, 'utf8'), { filename: path.basename(bundlePath) });
} else {
  vm.runInThisContext(dataSrc, { filename: 'nikke-search-data.js' });
  vm.runInThisContext(libSrc, { filename: 'nikke-search.js' });
}
const DATA = globalThis.NIKKE_SEARCH_DATA;
const NikkeSearch = globalThis.NikkeSearch;

const expectPath = process.argv[2];
const normPath = process.argv[3];
if (!expectPath || !normPath) {
  console.error('用法：compare.cjs <expect.json> <norm.json> [bundle.js]');
  process.exit(2);
}

const exp = JSON.parse(fs.readFileSync(expectPath, 'utf8'));
const norm = JSON.parse(fs.readFileSync(normPath, 'utf8'));

const diffs = [];
function diff(kind, where, goVal, jsVal) {
  diffs.push({ kind: kind, where: where, goVal: goVal, jsVal: jsVal });
}

function sameArray(a, b) {
  const x = Array.isArray(a) ? a : [];
  const y = Array.isArray(b) ? b : [];
  if (x.length !== y.length) {
    return false;
  }
  for (let i = 0; i < x.length; i++) {
    if (x[i] !== y[i]) {
      return false;
    }
  }
  return true;
}

function sameCands(a, b) {
  if (a.length !== b.length) {
    return false;
  }
  for (let i = 0; i < a.length; i++) {
    if (a[i].name !== b[i].name || a[i].weight !== b[i].weight || a[i].rule !== b[i].rule) {
      return false;
    }
  }
  return true;
}

function compareIndex() {
  const goIdx = exp.index;
  if (goIdx.maxLen !== DATA.maxLen) {
    diff('index', 'maxLen', goIdx.maxLen, DATA.maxLen);
  }

  const jsSingles = new Map();
  for (const row of DATA.singles) {
    const cands = [];
    for (let i = 1; i < row.length; i += 3) {
      cands.push({ name: DATA.chars[row[i]], weight: row[i + 1], rule: DATA.rules[row[i + 2]] });
    }
    jsSingles.set(row[0], cands);
  }
  if (goIdx.singles.length !== jsSingles.size) {
    diff('index', 'singles 数量', goIdx.singles.length, jsSingles.size);
  }
  for (const row of goIdx.singles) {
    const js = jsSingles.get(row.key);
    if (!js) {
      diff('index', 'singles[' + row.key + ']', '存在', '缺失');
      continue;
    }
    if (!sameCands(row.cands, js)) {
      diff('index', 'singles[' + row.key + '].cands', row.cands, js);
    }
  }

  const jsCombos = new Map();
  for (const row of DATA.combos) {
    jsCombos.set(row[0], {
      weight: row[1],
      targets: row.slice(2).map(function (ci) {
        return DATA.chars[ci];
      })
    });
  }
  if (goIdx.combos.length !== jsCombos.size) {
    diff('index', 'combos 数量', goIdx.combos.length, jsCombos.size);
  }
  for (const row of goIdx.combos) {
    const js = jsCombos.get(row.key);
    if (!js) {
      diff('index', 'combos[' + row.key + ']', '存在', '缺失');
      continue;
    }
    if (js.weight !== row.weight || !sameArray(row.targets, js.targets)) {
      diff('index', 'combos[' + row.key + ']', row, js);
    }
  }
}

function compareResults() {
  for (let i = 0; i < exp.corpus.length; i++) {
    const text = exp.corpus[i];
    const go = exp.results[i];
    const js = NikkeSearch.search(text);
    const tag = 'corpus[' + i + ']';

    if (go.text !== js.text) {
      diff('result', tag + '.text', go.text, js.text);
    }
    if (!sameArray(go.names, js.names)) {
      diff('result', tag + '.names', go.names, js.names);
    }

    const goChars = go.chars || [];
    if (goChars.length !== js.chars.length) {
      diff('result', tag + '.chars 数量', goChars.length, js.chars.length);
    } else {
      for (let k = 0; k < goChars.length; k++) {
        const gc = goChars[k];
        const jc = js.chars[k];
        const at = tag + '.chars[' + k + ']';
        if (gc.name !== jc.name) {
          diff('result', at + '.name', gc.name, jc.name);
        }
        if (gc.confidence !== jc.confidence) {
          diff('result', at + '.confidence', gc.confidence, jc.confidence);
        }
        if (gc.score !== jc.score) {
          diff('result', at + '.score', gc.score, jc.score);
        }
        if (gc.count !== jc.count) {
          diff('result', at + '.count', gc.count, jc.count);
        }
        if (!sameArray(gc.surfaces, jc.surfaces)) {
          diff('result', at + '.surfaces', gc.surfaces, jc.surfaces);
        }
      }
    }

    const goHits = go.hits || [];
    if (goHits.length !== js.hits.length) {
      diff('result', tag + '.hits 数量', goHits.length, js.hits.length);
    } else {
      for (let k = 0; k < goHits.length; k++) {
        const gh = goHits[k];
        const jh = js.hits[k];
        const at = tag + '.hits[' + k + ']';
        if (gh.start !== jh.start || gh.end !== jh.end) {
          diff('result', at + '.start/end', [gh.start, gh.end], [jh.start, jh.end]);
        }
        if (gh.surface !== jh.surface) {
          diff('result', at + '.surface', gh.surface, jh.surface);
        }
        if (!sameArray(gh.names, jh.names)) {
          diff('result', at + '.names', gh.names, jh.names);
        }
        if (!sameArray(gh.rules, jh.rules)) {
          diff('result', at + '.rules', gh.rules, jh.rules);
        }
        if (gh.weight !== jh.weight) {
          diff('result', at + '.weight', gh.weight, jh.weight);
        }
      }
    }

    for (let k = 0; k < js.hits.length; k++) {
      const h = js.hits[k];
      const at = tag + '.hits[' + k + '].utf16';
      if (text.slice(h.startUTF16, h.endUTF16) !== h.surface) {
        diff('utf16', at + ' slice', h.surface, text.slice(h.startUTF16, h.endUTF16));
      }
      if (Array.from(text.slice(0, h.startUTF16)).length !== h.start) {
        diff('utf16', at + ' start', h.start, Array.from(text.slice(0, h.startUTF16)).length);
      }
      if (Array.from(text.slice(0, h.endUTF16)).length !== h.end) {
        diff('utf16', at + ' end', h.end, Array.from(text.slice(0, h.endUTF16)).length);
      }
    }
  }
}

function compareGolden() {
  const res = NikkeSearch.search('😀诺饼');
  const hit = res.hits.find(function (h) {
    return h.surface === '诺饼';
  });
  if (!hit) {
    diff('golden', '😀诺饼 的「诺饼」命中', '存在', '缺失');
    return;
  }
  if (hit.start !== 1 || hit.end !== 3 || hit.startUTF16 !== 2 || hit.endUTF16 !== 4) {
    diff('golden', '😀诺饼 偏移', [1, 3, 2, 4], [hit.start, hit.end, hit.startUTF16, hit.endUTF16]);
  }
}

// 归一化差异来自引擎与 Go 的 Unicode 版本不同（V8 认识更多新字母的大小写映射）。
// 只要差异涉及的码点、及其两侧的归一化结果都不出现在任何键里，就不可能改变命中结果。
const normNotes = [];

function compareNorm() {
  const keyCps = new Set();
  for (const row of DATA.singles.concat(DATA.combos)) {
    for (const ch of Array.from(row[0])) {
      keyCps.add(ch.codePointAt(0));
    }
  }

  const js = new Map();
  for (let cp = 0; cp <= 0x10FFFF; cp++) {
    if (cp >= 0xD800 && cp <= 0xDFFF) {
      continue;
    }
    const out = NikkeSearch.normalizeCodePoint(cp);
    if (out !== cp) {
      js.set(cp, out);
    }
  }
  const go = new Map();
  for (const pair of norm.mappings) {
    go.set(pair[0], pair[1]);
  }

  const all = new Set();
  for (const cp of go.keys()) {
    all.add(cp);
  }
  for (const cp of js.keys()) {
    all.add(cp);
  }
  for (const cp of all) {
    const goVal = go.has(cp) ? go.get(cp) : cp;
    const jsVal = js.has(cp) ? js.get(cp) : cp;
    if (goVal === jsVal) {
      continue;
    }
    if (keyCps.has(cp) || keyCps.has(goVal) || keyCps.has(jsVal)) {
      diff('norm', 'cp ' + cp + '（会改变命中结果）', goVal, jsVal);
    } else {
      normNotes.push(cp);
    }
  }
}

compareIndex();
compareResults();
compareGolden();
compareNorm();

if (diffs.length === 0) {
  console.log(
    '对拍通过：' +
      exp.corpus.length +
      ' 条语料 / ' +
      exp.index.singles.length +
      ' 键 / ' +
      norm.mappings.length +
      ' 条归一化映射，命中结果零差异'
  );
  if (normNotes.length > 0) {
    console.log(
      '已知引擎 Unicode 版本差异 ' +
        normNotes.length +
        ' 处（不涉及任何键的码点，不影响命中结果）：' +
        normNotes.slice(0, 12).join(', ') +
        (normNotes.length > 12 ? ' …' : '')
    );
  }
  process.exit(0);
}

const MAX_SHOW = 10;
console.error('对拍失败：共 ' + diffs.length + ' 处差异，前 ' + Math.min(MAX_SHOW, diffs.length) + ' 条：');
for (const d of diffs.slice(0, MAX_SHOW)) {
  console.error('- [' + d.kind + '] ' + d.where);
  console.error('    Go: ' + JSON.stringify(d.goVal));
  console.error('    JS: ' + JSON.stringify(d.jsVal));
}
process.exit(1);
