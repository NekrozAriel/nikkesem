/*
 * nikkesem 搜索模式（浏览器端）
 *
 * 依赖：先引入 js/nikke-search-data.js（全局 NIKKE_SEARCH_DATA），再引入本文件。
 * 用法：NikkeSearch.search('诺诺饼阿长')
 *
 * 口径与 Go 侧 internal/nikke/search.go 一致：最大召回、未识别内容跳过不报错、
 * 每个角色只出现一次、权重相加、置信度取最强规则档位。
 */
var NikkeSearch = (function (root) {
  'use strict';

  var DATA = root.NIKKE_SEARCH_DATA;
  if (!DATA) {
    throw new Error('NikkeSearch：未找到 NIKKE_SEARCH_DATA，请先引入 js/nikke-search-data.js');
  }

  var CHARS = DATA.chars || [];
  var RULES = DATA.rules || [];
  var RULE_CONF = DATA.ruleConf || [];
  var MAXLEN = DATA.maxLen;
  var COMBO_RULE = '组合';
  var COMBO_RULE_IDX = RULES.indexOf(COMBO_RULE);

  var singlesMap = new Map();
  var combosMap = new Map();

  function codePointLen(s) {
    return Array.from(s).length;
  }

  function fail(msg) {
    throw new Error('NikkeSearch：' + msg);
  }

  function checkCharIdx(ci, key) {
    if (!(ci >= 0 && ci < CHARS.length)) {
      fail('键「' + key + '」的角色下标越界：' + ci);
    }
  }

  function checkRuleIdx(ri, key) {
    if (!(ri >= 0 && ri < RULES.length)) {
      fail('键「' + key + '」的规则下标越界：' + ri);
    }
  }

  function validate() {
    if (!Array.isArray(CHARS) || !Array.isArray(RULES) || !Array.isArray(RULE_CONF)) {
      fail('数据文件缺少 chars/rules/ruleConf');
    }
    if (RULES.length !== RULE_CONF.length) {
      fail('rules 与 ruleConf 数量不一致');
    }
    if (COMBO_RULE_IDX < 0) {
      fail('规则表缺少「组合」');
    }
    if (!Array.isArray(DATA.singles) || DATA.singles.length !== DATA.keyCount) {
      fail('singles 数量与 keyCount 不一致');
    }
    if (!Array.isArray(DATA.combos) || DATA.combos.length !== DATA.comboCount) {
      fail('combos 数量与 comboCount 不一致');
    }

    var candCount = 0;
    var maxKeyLen = 0;
    var i, j, row, key, klen;

    for (i = 0; i < DATA.singles.length; i++) {
      row = DATA.singles[i];
      key = row[0];
      if (typeof key !== 'string' || key === '') {
        fail('singles 第 ' + i + ' 条缺少键');
      }
      if (row.length < 4 || (row.length - 1) % 3 !== 0) {
        fail('键「' + key + '」的候选三元组不完整');
      }
      if (singlesMap.has(key)) {
        fail('键「' + key + '」重复');
      }
      candCount += (row.length - 1) / 3;
      klen = codePointLen(key);
      if (klen > maxKeyLen) {
        maxKeyLen = klen;
      }
      for (j = 1; j < row.length; j += 3) {
        checkCharIdx(row[j], key);
        if (!(row[j + 1] > 0)) {
          fail('键「' + key + '」的权重非法');
        }
        checkRuleIdx(row[j + 2], key);
      }
      singlesMap.set(key, row);
    }

    for (i = 0; i < DATA.combos.length; i++) {
      row = DATA.combos[i];
      key = row[0];
      if (typeof key !== 'string' || key === '') {
        fail('combos 第 ' + i + ' 条缺少键');
      }
      if (row.length < 3) {
        fail('组合「' + key + '」缺少权重或目标');
      }
      if (!(row[1] > 0)) {
        fail('组合「' + key + '」的权重非法');
      }
      if (combosMap.has(key)) {
        fail('组合「' + key + '」重复');
      }
      klen = codePointLen(key);
      if (klen > maxKeyLen) {
        maxKeyLen = klen;
      }
      for (j = 2; j < row.length; j++) {
        checkCharIdx(row[j], key);
      }
      combosMap.set(key, row);
    }

    if (candCount !== DATA.candCount) {
      fail('候选总数 ' + candCount + ' 与 candCount ' + DATA.candCount + ' 不一致');
    }
    if (maxKeyLen !== MAXLEN) {
      fail('最长键 ' + maxKeyLen + ' 与 maxLen ' + MAXLEN + ' 不一致');
    }
  }

  // Go 的 unicode.ToLower 是简单映射、一进一出；JS 的 toLowerCase 是完整映射、可能变长，
  // 一旦长度变化，归一化串与原文的下标就会错位，所以结果不是恰好 1 个码点时保留原码点。
  function lowerCodePoint(cp) {
    if (cp >= 0x41 && cp <= 0x5A) {
      return cp + 0x20;
    }
    if (cp < 0x80) {
      return cp;
    }
    if (cp === 0x130) {
      return 0x69;
    }
    var lowered = Array.from(String.fromCodePoint(cp).toLowerCase());
    if (lowered.length !== 1) {
      return cp;
    }
    return lowered[0].codePointAt(0);
  }

  // 顺序与 Go 的 normalizeRune 一致：先全角转半角，再表意空格转空格，最后才小写。
  function normalizeCodePoint(cp) {
    if (cp >= 0xFF01 && cp <= 0xFF5E) {
      cp -= 0xFEE0;
    }
    if (cp === 0x3000) {
      return 0x20;
    }
    return lowerCodePoint(cp);
  }

  function isLatinDigit(cp) {
    return (cp >= 0x61 && cp <= 0x7A) || (cp >= 0x41 && cp <= 0x5A) || (cp >= 0x30 && cp <= 0x39);
  }

  function uniqSurfaces(surfs) {
    var order = [];
    var i;
    for (i = 0; i < surfs.length; i++) {
      order.push(i);
    }
    order.sort(function (x, y) {
      var a = surfs[x];
      var b = surfs[y];
      if (a.start !== b.start) {
        return a.start - b.start;
      }
      if (a.end !== b.end) {
        return b.end - a.end;
      }
      return x - y;
    });
    var out = [];
    var seen = new Set();
    for (i = 0; i < order.length; i++) {
      var s = surfs[order[i]].surface;
      if (seen.has(s)) {
        continue;
      }
      seen.add(s);
      out.push(s);
    }
    return out;
  }

  function search(text) {
    var src = text === null || text === undefined ? '' : String(text);
    var result = { text: src, names: [], chars: [], hits: [] };
    var cps = Array.from(src);
    var n = cps.length;
    if (n === 0) {
      return result;
    }

    var norm = new Array(n);
    var isLD = new Uint8Array(n);
    var u16 = new Int32Array(n + 1);
    var offset = 0;
    var i;
    for (i = 0; i < n; i++) {
      var ch = cps[i];
      var nc = normalizeCodePoint(ch.codePointAt(0));
      norm[i] = nc;
      isLD[i] = isLatinDigit(nc) ? 1 : 0;
      u16[i] = offset;
      offset += ch.length;
    }
    u16[n] = offset;

    var agg = new Map();
    var hits = [];

    function record(ci, weight, ruleIdx, start, end) {
      var a = agg.get(ci);
      if (!a) {
        a = { ci: ci, conf: 0, score: 0, count: 0, surfs: [] };
        agg.set(ci, a);
      }
      var conf = RULE_CONF[ruleIdx];
      if (conf > a.conf) {
        a.conf = conf;
      }
      a.score += weight;
      a.count++;
      a.surfs.push({ start: start, end: end, surface: src.slice(u16[start], u16[end]) });
    }

    function makeHit(start, end, names, rules, weight) {
      return {
        start: start,
        end: end,
        startUTF16: u16[start],
        endUTF16: u16[end],
        surface: src.slice(u16[start], u16[end]),
        names: names,
        rules: rules,
        weight: weight
      };
    }

    var s, l, idx, key, keyHasLD, combo, cands, cnames, crules, cseen, t, snames, srules, sseen, k, ci, w, ri, sweight;
    for (s = 0; s < n; s++) {
      var maxL = MAXLEN < n - s ? MAXLEN : n - s;
      key = '';
      keyHasLD = false;
      for (l = 1; l <= maxL; l++) {
        idx = s + l - 1;
        key += String.fromCodePoint(norm[idx]);
        if (isLD[idx] === 1) {
          keyHasLD = true;
        }
        // 拉丁/数字短码必须覆盖它所在的整个连续拉丁数字串。
        if (keyHasLD) {
          if (isLD[s] === 1 && s > 0 && isLD[s - 1] === 1) {
            continue;
          }
          if (isLD[idx] === 1 && s + l < n && isLD[s + l] === 1) {
            continue;
          }
        }

        // 同 span 先 combo 后 singles，与 Go 的 push 顺序一致（稳定排序的隐式 tiebreak）。
        combo = combosMap.get(key);
        if (combo) {
          cnames = [];
          crules = [];
          cseen = new Set();
          for (t = 2; t < combo.length; t++) {
            if (cseen.has(combo[t])) {
              continue;
            }
            cseen.add(combo[t]);
            cnames.push(CHARS[combo[t]]);
            crules.push(COMBO_RULE);
            record(combo[t], combo[1], COMBO_RULE_IDX, s, s + l);
          }
          if (cnames.length > 0) {
            hits.push(makeHit(s, s + l, cnames, crules, combo[1]));
          }
        }

        cands = singlesMap.get(key);
        if (cands) {
          snames = [];
          srules = [];
          sseen = new Set();
          sweight = 0;
          for (k = 1; k < cands.length; k += 3) {
            ci = cands[k];
            w = cands[k + 1];
            ri = cands[k + 2];
            if (sseen.has(ci)) {
              continue;
            }
            sseen.add(ci);
            snames.push(CHARS[ci]);
            srules.push(RULES[ri]);
            record(ci, w, ri, s, s + l);
            if (w > sweight) {
              sweight = w;
            }
          }
          if (snames.length > 0) {
            hits.push(makeHit(s, s + l, snames, srules, sweight));
          }
        }
      }
    }

    var order = [];
    for (i = 0; i < hits.length; i++) {
      order.push(i);
    }
    order.sort(function (x, y) {
      var a = hits[x];
      var b = hits[y];
      if (a.start !== b.start) {
        return a.start - b.start;
      }
      if (a.end !== b.end) {
        return b.end - a.end;
      }
      if (a.weight !== b.weight) {
        return b.weight - a.weight;
      }
      return x - y;
    });
    for (i = 0; i < order.length; i++) {
      result.hits.push(hits[order[i]]);
    }

    var list = [];
    agg.forEach(function (a) {
      list.push(a);
    });
    list.sort(function (a, b) {
      if (a.conf !== b.conf) {
        return b.conf - a.conf;
      }
      if (a.score !== b.score) {
        return b.score - a.score;
      }
      return a.ci - b.ci;
    });
    for (i = 0; i < list.length; i++) {
      var item = list[i];
      result.chars.push({
        name: CHARS[item.ci],
        confidence: item.conf,
        score: item.score,
        count: item.count,
        surfaces: uniqSurfaces(item.surfs)
      });
      result.names.push(CHARS[item.ci]);
    }
    return result;
  }

  validate();

  return {
    version: 1,
    search: search,
    normalizeCodePoint: normalizeCodePoint
  };
})(typeof window !== 'undefined' ? window : globalThis);
