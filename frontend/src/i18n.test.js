import { test } from 'node:test';
import assert from 'node:assert/strict';
import { get } from 'svelte/store';
import { readdir, readFile } from 'node:fs/promises';

const storage = new Map([['language', 'ja']]);
globalThis.localStorage = { getItem: key => storage.get(key), setItem: (key, value) => storage.set(key, value) };
globalThis.document = { documentElement: {} };
const { locale, t } = await import('./i18n.js');

test('literal interface translations cover every supported language', async () => {
  const dictionaries = await Promise.all(['./i18n-app.js', './i18n-hardware.js', './i18n-warehouse.js', './i18n-public.js'].map(path => import(path)));
  const translations = Object.assign({}, ...dictionaries.map(module => module.default));
  for (const file of (await readdir(new URL('.', import.meta.url))).filter(name => name.endsWith('.svelte'))) {
    const source = await readFile(new URL(file, import.meta.url), 'utf8');
    for (const [, key] of source.matchAll(/\$t\('([^']+)'/g)) {
      if (/[\u4e00-\u9fff]/.test(key)) assert.ok(translations[key]?.length === 3 && translations[key].every(Boolean), `${file}: missing translation for ${key}`);
    }
  }
});

test('project workspace and personal homepage use all four languages', () => {
  const expected = {
    'zh-CN': ['甘特图', '资源请求', '编辑个人主页', '只读'],
    'zh-TW': ['甘特圖', '資源請求', '編輯個人首頁', '唯讀'],
    ja: ['ガントチャート', 'リソースリクエスト', '公開プロフィールを編集', '閲覧のみ'],
    en: ['Gantt chart', 'Resource requests', 'Edit profile page', 'Read only'],
  };
  for (const [language, values] of Object.entries(expected)) {
    locale.set(language);
    assert.deepEqual(['甘特图', '资源请求', '编辑个人主页', '只读'].map(key => get(t)(key)), values);
  }
  locale.set('ja');
});

test('new project and collaboration text has every translation', async () => {
  const dictionaries = await Promise.all(['./i18n-app.js', './i18n-hardware.js', './i18n-warehouse.js', './i18n-public.js'].map(path => import(path)));
  const translations = Object.assign({}, ...dictionaries.map(module => module.default));
  const keys = ['项目工作区', '项目参与者', '返回项目信息', '暂无协作成员。', '任务与进度', '新建任务', '项目视图', '看板', '甘特图', '未排期', '设置日期', '调整开始日期', '平移任务日期', '调整结束日期', '查看任务', '资源请求', '新建请求', '请求标题', '请求说明', '提交请求', '关闭请求', '重新开启', '已关闭', '协作项目', '暂无协作项目。', '协作项目加载失败。', '管理项目', '管理协作', '项目可见性', '只读', '读写', '邀请协作者', '邀请后，对方接受后才会加入项目并获得所选权限。', '项目邀请', '邀请人', '接受邀请', '拒绝邀请', '暂无待处理邀请。', '查看项目', '已加入项目。', '邀请加载失败。', '邀请处理失败，请刷新后重试。', '发送邀请后，对方接受后才会加入项目并获得所选权限。', '待处理邀请', '撤回邀请', '邀请失败，请检查成员编号和权限。', '私有项目', '私有项目消息', '你已无法查看此项目的消息。', '编辑个人主页', '公开我的个人主页', '编辑主页内容', '账户设置', '搜索成员或编号', '移除成员 {name}', '没有匹配的成员。', '负责人', '任务边框色', '默认', '红色', '橙色', '黄色', '绿色', '蓝色', '紫色', '超期未完成', '每个任务最多添加 10 位负责人。', '向上移动', '向下移动', '任务移动失败，请重试。', '加入申请', '申请审批', '批准权限', '等待有写权限的参与者审批。', '暂无待处理申请。', '申请加载失败。', '审批失败，请重试。', '填写参与身份和帮助内容后，等待项目参与者审批。', '申请已提交，等待项目参与者审批。'];
  for (const key of keys) assert.ok(translations[key]?.length === 3 && translations[key].every(Boolean), `missing translation: ${key}`);
});

test('task drag labels are translated in all supported languages', () => {
  const expected = {
    'zh-CN': ['任务详情', '拖动任务', '任务已移动'],
    'zh-TW': ['任務詳情', '拖曳任務', '任務已移動'],
    ja: ['タスクの詳細', 'タスクをドラッグ', 'タスクを移動しました'],
    en: ['Task details', 'Drag task', 'Task moved'],
  };
  for (const [language, values] of Object.entries(expected)) {
    locale.set(language);
    assert.deepEqual(['任务详情', '拖动任务', '任务已移动'].map(key => get(t)(key)), values);
  }
  locale.set('ja');
});

test('language selection persists, updates document and translates parameters', () => {
  assert.equal(get(locale), 'ja');
  assert.equal(document.documentElement.lang, 'ja');
  assert.equal(get(t)('登录'), 'ログイン');
  assert.equal(get(t)('评测文章'), 'レビュー記事');
  assert.equal(get(t)('仅内部成员可见'), '内部メンバーのみ閲覧可能');
  assert.equal(get(t)('发布信息'), '情報を投稿');
  assert.equal(get(t)('Invalid credentials.'), '認証情報が正しくありません。');
  locale.set('en');
  assert.equal(storage.get('language'), 'en');
  assert.equal(document.documentElement.lang, 'en');
  assert.equal(get(t)('请求失败（{status}）', { status: 503 }), 'Request failed (503)');
  assert.equal(get(t)('发布信息'), 'Publish content');
  assert.equal(get(t)('评测文章'), 'Review articles');
  assert.equal(get(t)('其他'), 'Other');
  locale.set('zh-TW');
  assert.equal(get(t)('登录'), '登入');
  assert.equal(get(t)('发布信息'), '發布資訊');
  locale.set('zh-CN');
  assert.equal(get(t)('登录'), '登录');
  assert.equal(get(t)('Invalid credentials.'), '凭据无效。');
});

test('administrator invitation notice interpolates the code in every language', () => {
  const key = '申请已通过。请将邀请码 {code} 发给申请人（24小时内有效）。';
  for (const language of ['zh-CN', 'zh-TW', 'ja', 'en']) {
    locale.set(language);
    const translated = get(t)(key, { code: 'TEST-CODE' });
    assert.match(translated, /TEST-CODE/);
    assert.doesNotMatch(translated, /\{code\}/);
    if (language === 'ja' || language === 'en') assert.doesNotMatch(translated, /申请已通过/);
  }
});

test('hardware and review article interface copy has translations for every supported locale', () => {
  const keys = [
    '评测文章', '发布信息', '选择要发布的信息类型。', '发布类型', '评测', '项目', '请先登录后发布内容。', '硬件数据库', '硬件基本信息及其关联的评测文章。', '添加硬件', '编辑硬件', '返回',
    '副标题（可选）', '搜索硬件', '已选择的硬件', '分类', '自定义分类', '例如：采集卡', '名称', '品牌', '型号 / 副标题', '备注（可选）', '保存硬件',
    '备注', '关联', '相关评测文章', '暂无关联评测文章。', '暂无硬件记录。', '查看硬件信息', '硬件分类',
    '发表评测文章', '撰写文章并关联硬件数据库中的产品。', '请先登录后发表文章。', '发布评测、体验和硬件相关内容。',
    '文章标题', '摘要', '正文（支持 Markdown）', '文章图片', '关联硬件（可多选）', '关联硬件',
    '暂无可关联硬件。', '仅内部成员可见', '正在发布…', '发布评测文章', '返回评测文章', '公开', '内部',
    '文章不存在或不可见。', '成员发布的硬件评测与体验。', '暂无评测文章。',
  ];
  for (const language of ['zh-CN', 'zh-TW', 'ja', 'en']) {
    locale.set(language);
    for (const key of keys) {
      const translated = get(t)(key);
      assert.ok(translated, `${language}: ${key} should have a translation`);
      if (language === 'ja' || language === 'en') assert.notEqual(translated, key, `${language}: ${key} fell back to source text`);
    }
  }
  locale.set('zh-TW');
  assert.equal(get(t)('评测文章'), '評測文章');
  assert.equal(get(t)('仅内部成员可见'), '僅內部成員可見');
});
