const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const ts = require('typescript');

function setup() {
  let success, failure;
  const axios = { defaults: {}, interceptors: { request: { use() {} }, response: { use(a, b) { success = a; failure = b; } } } };
  const exports = {};
  const source = fs.readFileSync(require('node:path').join(__dirname, '../src/utils/request.ts'), 'utf8');
  vm.runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, esModuleInterop: true } }).outputText, {
    exports, require: (name) => name === 'axios' ? axios : { baseURL: '/api' },
    window: { location: { pathname: '/' } }, setTimeout, clearTimeout,
  });
  const store = {
    currentUser: { accessToken: 'fake-user-old' }, currentAdmin: { accessToken: 'fake-admin-old' },
    loadCurrentUser(value) { this.currentUser = value; }, loadCurrentAdmin(value) { this.currentAdmin = value; },
  };
  const route = { path: '/backendMain', matched: [{ meta: { requiresAuth: true } }] };
  exports.setStoreGetter(() => store);
  exports.setRouter({ currentRoute: { value: route }, push() { return Promise.resolve(); } });
  const response = (token, newToken, code = 0) => ({ config: { headers: { Authorization: `Token ${token}` } }, headers: { 'x-new-token': newToken }, data: { code } });
  return { success, failure, store, route, response };
}

test('user renewal arriving on an admin page updates only its originating account', () => {
  const x = setup();
  x.success(x.response('fake-user-old', 'fake-user-new'));
  assert.equal(x.store.currentUser.accessToken, 'fake-user-new');
  assert.equal(x.store.currentAdmin.accessToken, 'fake-admin-old');
});

test('late unauthorized and renewal responses cannot replace an already renewed session', async () => {
  const x = setup();
  x.success(x.response('fake-user-old', 'fake-user-new'));
  await assert.rejects(x.failure({ response: { ...x.response('fake-user-old'), status: 401 } }));
  x.success(x.response('fake-user-old', 'fake-user-stale'));
  assert.equal(x.store.currentUser.accessToken, 'fake-user-new');
});

test('an expired admin request clears only the admin account after navigating to the front', async () => {
  const x = setup();
  x.route.path = '/user'; x.route.matched = [];
  await assert.rejects(x.failure({ response: { ...x.response('fake-admin-old'), status: 401 } }));
  assert.equal(x.store.currentAdmin, null);
  assert.equal(x.store.currentUser.accessToken, 'fake-user-old');
});
