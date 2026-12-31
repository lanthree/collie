package web

import (
	"os"
	"strings"
	"testing"
)

func TestIdentityCacheBeforePaint(t *testing.T) {
	script := `
const fs = require('fs'), vm = require('vm'), assert = require('assert');
const html = fs.readFileSync('web/index.html', 'utf8');
const script = html.match(/<script id="identity-cache-script">([\s\S]*?)<\/script>/)[1];
const avatar = 'data:image/png;base64,' + Buffer.from('\x89PNG\r\n\x1a\n', 'binary').toString('base64');
function run(values, search = '', missing = []) {
 const items = new Map(Object.entries(values)), listeners = new Map(), nodes = new Map(), pendingNodes = new Map();
 const metrics = { decodes: [], observers: [], reloads: 0 };
 for (const selector of ['.plan-title', '#mob-sheet-name', '#nav-collie .nav-ico', '#mob-collie-ico', '#mob-sheet-av', 'link[rel="icon"]']) {
  const node = { textContent: 'Collie', href: '/icon.svg?v=original', getAttribute(k) { return this[k]; }, removeAttribute(k) { delete this[k]; }, replaceChildren(img) { this.firstElementChild = img; } };
  (missing.includes(selector) ? pendingNodes : nodes).set(selector, node);
 }
 const window = { addEventListener: (name, fn) => listeners.set(name, fn), dispatchEvent: event => listeners.get(event.type)?.(event) };
 const ctx = { window, location: { search, reload() { metrics.reloads++; } }, URLSearchParams, Event,
 localStorage: { getItem: k => items.get(k) ?? null, setItem: (k,v) => items.set(k,v), removeItem: k => items.delete(k) },
 document: { querySelector: s => nodes.get(s), createElement: () => ({ getAttribute(k) { return this[k]; } }), documentElement: {}, addEventListener() {} },
 MutationObserver: class { constructor(callback) { this.callback = callback; this.disconnected = false; metrics.observers.push(this); } observe() {} disconnect() { this.disconnected = true; } },
 // Ordinary HTTP: crypto.randomUUID is absent, and decoding is bounded to 12 bytes.
 crypto: {}, atob: value => { metrics.decodes.push(value.length); return Buffer.from(value, 'base64').toString('binary'); },
 btoa() { throw new Error('full base64 round-trip must not run'); } };
 vm.createContext(ctx); vm.runInContext(script, ctx);
 return { cache: window.__collieIdentityCache, nodes, pendingNodes, items, listeners, metrics, window };
}
const values = { 'collie.authToken': 'account-a', 'collie.identity': JSON.stringify({ assistant_name: 'Nexus', assistant_avatar: avatar }) };
let r = run(values);
assert.equal(r.nodes.get('.plan-title').textContent, 'Nexus');
assert.equal(r.nodes.get('#nav-collie .nav-ico').firstElementChild.src, avatar);
assert.equal(r.nodes.get('link[rel="icon"]').href, avatar);
assert.equal(r.cache.defaultIcon, '/icon.svg?v=original');
assert.equal(r.metrics.observers.length, 0, 'all targets already painted');
assert.equal(r.metrics.decodes.length, 1, 'head validates once');
for (const search of ['?t=account-b', '?pair=new']) assert.equal(run(values, search).cache.profile, null);
assert.equal(run({ ...values, 'collie.authToken': '' }).cache.profile, null);
for (const value of [null, [], { assistant_name: 3, assistant_avatar: '' }, { assistant_name: 'x'.repeat(33), assistant_avatar: '' }, { assistant_name: 'x', assistant_avatar: 'javascript:alert(1)' }, { assistant_name: 'x', assistant_avatar: 'data:image/png;base64,YQ==' }, { assistant_name: 'x', assistant_avatar: 'data:image/svg+xml;base64,PHN2Zz4=' }, { assistant_name: 'x', assistant_avatar: 'data:image/png;base64,' + 'A'.repeat(90000) }, { assistant_name: 'x', assistant_avatar: avatar.slice(0, -2) + 'p=' }, { assistant_name: 'x', assistant_avatar: 'data:image/jpeg;base64,/9j/AB==' }]) assert.equal(r.cache.valid(value), null);
for (const size of [48 * 1024, 65536, 65537]) {
 const bytes = Buffer.alloc(size); Buffer.from('\x89PNG\r\n\x1a\n', 'binary').copy(bytes);
 const v = r.cache.valid({ assistant_name: 'Large', assistant_avatar: 'data:image/png;base64,' + bytes.toString('base64') });
 assert.equal(!!v, size <= 65536);
}
for (const [mime, bytes] of [['jpeg', '\xff\xd8\xff'], ['webp', 'RIFFxxxxWEBP']]) assert.ok(r.cache.valid({ assistant_name: 'x', assistant_avatar: 'data:image/' + mime + ';base64,' + Buffer.from(bytes, 'binary').toString('base64') }));
assert.ok(r.metrics.decodes.every(length => length <= 16));
r.cache.write({ assistant_name: 'LAN', assistant_avatar: avatar });
assert.equal(run(Object.fromEntries(r.items)).cache.profile.assistant_name, 'LAN', 'plain HTTP cache survives reload');
r.cache.write({ assistant_name: 'Reset', assistant_avatar: '' });
assert.equal(r.cache.read().assistant_avatar, '');
let delayed = run(values, '', ['#nav-collie .nav-ico']);
assert.equal(delayed.metrics.observers.length, 1);
assert.equal(delayed.metrics.observers[0].disconnected, false);
for (const [selector, node] of delayed.pendingNodes) delayed.nodes.set(selector, node);
delayed.metrics.observers[0].callback();
assert.equal(delayed.nodes.get('#nav-collie .nav-ico').firstElementChild.src, avatar);
assert.equal(delayed.metrics.observers[0].disconnected, true, 'observer stops when targets are complete');
const epoch = r.cache.epoch; r.cache.clear(); assert.ok(r.cache.epoch > epoch); assert.equal(r.cache.profile, null); assert.equal(r.cache.read(), null);
const source = fs.readFileSync('web/js/00-core-api-pickers.js', 'utf8');
const load = source.slice(source.indexOf('  async function loadIdentity('), source.indexOf('  async function saveIdentityPatch('));
r = run(values);
let chromePaints = 0;
const seed = source.slice(source.indexOf('  const identityProfile ='), source.indexOf('  let identityLoadPromise'));
const seedContext = { window: r.window, applyIdentityToChrome() { chromePaints++; } };
vm.createContext(seedContext);
const read = r.cache.read; r.cache.read = () => { throw new Error('head snapshot must be reused'); };
vm.runInContext(seed + '\nglobalThis.identity = identityProfile;', seedContext);
r.cache.read = read;
assert.equal(seedContext.identity.assistant_name, 'Nexus');
for (const key of ['collie.authToken', null]) {
 r.listeners.get('storage')({ key });
 assert.equal(r.metrics.reloads, 0);
 assert.equal(r.cache.profile, null);
 assert.equal(seedContext.identity.assistant_name, '');
}
assert.equal(seedContext.identity.rev, 2); assert.equal(chromePaints, 2);

(async () => {
 let paints = 0, writes = 0, resolve, epoch = 0, token = 'a';
 const context = { window: { __collieIdentityCache: { get epoch() { return epoch; }, write() { writes++; } } },
  identityDisplayName: () => 'Nexus', collieAvatarSrc: () => avatar, booted: true,
  authBackup: { get: () => token }, identityProfile: { loaded: true }, applyIdentityView() {}, applyIdentityToChrome() { paints++; },
  api: () => new Promise(r => { resolve = r; }) };
 vm.createContext(context); vm.runInContext('let identityLoadPromise = null;\n' + load, context);
 let pending = context.loadIdentity(); resolve({ assistant_name: 'Nexus', assistant_avatar: avatar }); await pending;
 assert.equal(paints, 1); assert.equal(writes, 1); // unchanged identity still syncs all chrome
 pending = context.loadIdentity(); epoch++; resolve({ assistant_name: 'Old account', assistant_avatar: avatar }); await pending;
 assert.equal(paints, 1); assert.equal(writes, 1); // logout invalidates in-flight response
 pending = context.loadIdentity(); token = 'b'; resolve({ assistant_name: 'Old account', assistant_avatar: avatar }); await pending;
 assert.equal(paints, 1); assert.equal(writes, 1);
})().catch(e => { console.error(e); process.exitCode = 1; });

`
	out, err := runNodeScriptOutput(t, "..", script)
	if err != nil {
		t.Fatalf("identity cache: %v\n%s", err, out)
	}
}

func TestIdentityCacheSurvivesRecoverableAuth(t *testing.T) {
	script := `
const fs = require('fs'), vm = require('vm'), assert = require('assert');
const source = fs.readFileSync('web/js/00-core-api-pickers.js', 'utf8');
const start = source.indexOf('    if (res.status === 401) {', source.indexOf('  async function api('));
assert.ok(start >= 0);
const end = source.indexOf('    if (!r.hub && isGatewayAuthChallenge', start);
const branch = source.slice(start, end);
const load = source.slice(source.indexOf('  async function loadIdentity('), source.indexOf('  async function saveIdentityPatch('));
(async () => {
 for (const recovery of ['ok', 'transient', 'revoked', 'forbidden']) {
  let clears = 0, paints = 0, writes = 0, attempts = 0, epoch = 0;
  const ctx = { window: { __collieIdentityCache: { get epoch() { return epoch; }, write() { writes++; } } },
    identityDisplayName: () => 'Nexus', collieAvatarSrc: () => 'custom.png', identityProfile: { loaded: true, rev: 0 }, loginSeq: 0,
    authBackup: { get: () => 'same-token' }, applyIdentityView() {}, applyIdentityToChrome() { paints++; },
    isLocalAuth401: res => res.status === 401, isLocalAuth403: res => res.status === 403,
    clearIdentityCache() { clears++; epoch++; }, clearSnapCache() {}, showLogin() { ctx.clearIdentityCache(); },
    restoreSessionState: async () => recovery, setConnDotState() {}, scheduleSessionAutoRecover() {}, tx: (_, fallback) => fallback,
    cachePreAuth: true, hydratedFromCache: false, liveSuperSynced: false,
  };
  vm.createContext(ctx);
  vm.runInContext('async function handle(res, opts = {}) { const r = {}, path = "/api/session";\n' + branch + '\nreturn { assistant_name: "Nexus" }; }\nlet identityLoadPromise = null;\n' + load, ctx);
  ctx.api = async (_, opts) => {
    attempts++;
    return ctx.handle({ status: opts?._retried ? 200 : recovery === 'forbidden' ? 403 : 401 }, opts);
  };
  if (recovery === 'ok') {
    await ctx.loadIdentity();
    assert.equal(attempts, 2); assert.equal(clears, 0); assert.equal(epoch, 0);
    assert.equal(paints, 1); assert.equal(writes, 1, 'renewed cookie response must update identity');
  } else if (recovery === 'transient') {
    await assert.rejects(ctx.api('/api/session'), error => error.status === 503 && error.transient);
    assert.equal(clears, 0); assert.equal(epoch, 0);
  } else {
    await assert.rejects(ctx.api('/api/session'));
    assert.equal(clears, 1, 'confirmed auth failure clears identity via login');
  }
 }
})().catch(error => { console.error(error); process.exitCode = 1; });
`
	out, err := runNodeScriptOutput(t, "..", script)
	if err != nil {
		t.Fatalf("identity auth recovery: %v\n%s", err, out)
	}
}

func TestBitmapAvatarFrameScope(t *testing.T) {
	raw, err := os.ReadFile("css/07-header-onboarding-sidebar.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(raw)
	for _, want := range []string{".avatar:has(> img.av-bitmap)::after", "#nav-collie .nav-ico:has(> img.av-bitmap)::after", "#v-collie .say > .avatar img.av-bitmap", ".side #nav-collie .nav-ico img.av-bitmap", "border: 1px solid var(--line); pointer-events: none;"} {
		if !strings.Contains(css, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(css, ".avatar:has(> img)") || strings.Contains(css, ".avatar img {") {
		t.Fatal("bitmap styles affect default icons")
	}
	base, err := os.ReadFile("css/01b-selection-bubbles-sys.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(base), ".avatar img { display: block; width: 20px; height: 20px; }") {
		t.Fatal("desktop default icon size changed")
	}
	mobile, err := os.ReadFile("css/03-responsive-views-pickers.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mobile), "#v-collie .say > .avatar img { width: 16px; height: 16px; }") {
		t.Fatal("mobile default icon size changed")
	}
}
