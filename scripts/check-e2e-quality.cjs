const { readdirSync, readFileSync } = require('node:fs');
const path = require('node:path');

function violations(source) {
  const rules = [
    [/\btest(?:\.describe)?\.(?:skip|fixme|only)\s*\(/, '禁止跳过、待修和独占测试'],
    [/\bwaitForTimeout\s*\(/, '使用可观察状态断言，不使用固定等待'],
    [/\.catch\s*\([^)]*=>\s*(?:false|true|undefined)/, '禁止吞掉页面加载错误'],
    [/\b(?:errors|jsErrors)\.filter\s*\(/, '禁止过滤运行时错误'],
    [/\.length\s*\)\s*\.toBeGreaterThan\s*\(\s*20\s*\)/, '禁止页面文本长度弱断言'],
    [/require\(['"]@playwright\/test['"]\)/, '测试必须通过 fixtures.cjs 加载严格错误检查'],
  ];
  return rules.filter(([pattern]) => pattern.test(source)).map(([, message]) => message);
}

function check(directory) {
  const failures = [];
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const file = path.join(directory, entry.name);
    if (entry.isDirectory()) failures.push(...check(file));
    else if (/\.spec\.[cm]?js$/.test(entry.name)) {
      for (const message of violations(readFileSync(file, 'utf8'))) failures.push(`${file}: ${message}`);
    }
  }
  return failures;
}

if (require.main === module) {
  const failures = check(path.resolve(__dirname, '../frontend/e2e'));
  if (failures.length) {
    console.error(failures.join('\n'));
    process.exitCode = 1;
  } else console.log('E2E 质量规则通过');
}
module.exports = { violations, check };
