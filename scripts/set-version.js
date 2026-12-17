#!/usr/bin/env node

const { readFileSync, writeFileSync } = require('node:fs');
const path = require('node:path');
const { PLATFORM_TARGETS } = require('./npm/platforms');

const version = process.argv[2];
if (process.argv.length !== 3 || !/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-rc\.(0|[1-9]\d*))?$/.test(version)) {
  throw new Error('Usage: npm run version:set -- 1.2.3 or 1.2.3-rc.1');
}

const file = path.join(__dirname, '..', 'package.json');
const pkg = JSON.parse(readFileSync(file, 'utf8'));
pkg.version = version;
for (const { packageName } of PLATFORM_TARGETS) {
  pkg.optionalDependencies[packageName] = version;
}
writeFileSync(file, JSON.stringify(pkg, null, 2) + '\n');
console.log(`Updated ${pkg.name} and ${PLATFORM_TARGETS.length} platform dependencies to ${version}`);
