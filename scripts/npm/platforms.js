const path = require('node:path');
const targets = require('../build/targets.json');

const ROOT = path.resolve(__dirname, '..', '..');
const DIST_DIR = path.join(ROOT, 'dist');
const PACKAGES_DIR = path.join(ROOT, 'npm');
const NPM_SCOPE = '@ricequant2026';

const PLATFORM_TARGETS = targets.map((target) => ({
  ...target,
  packageName: `${NPM_SCOPE}/rqdata-cli-${target.key}`,
  packageDir: path.join(PACKAGES_DIR, `rqdata-cli-${target.key}`)
}));

function findCurrentTarget() {
  return findTargetByKey(`${process.platform}-${process.arch}`);
}

function findTargetByKey(key) {
  return PLATFORM_TARGETS.find((target) => target.key === key) || null;
}

module.exports = {
  DIST_DIR,
  NPM_SCOPE,
  PACKAGES_DIR,
  PLATFORM_TARGETS,
  findTargetByKey,
  findCurrentTarget
};
