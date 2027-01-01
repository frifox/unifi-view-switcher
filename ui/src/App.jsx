import { useCallback, useEffect, useRef, useState } from 'react';
import { api, authHeaders, clearToken, setToken, whenRejected } from './api.js';
import { AppContext } from './context.js';
import { pruneViews } from './model.js';
import ParkedDialog from './dialogs/ParkedDialog.jsx';
import RuleDialog from './dialogs/RuleDialog.jsx';
import ViewDialog from './dialogs/ViewDialog.jsx';
import Live from './pages/Live.jsx';
import Rules from './pages/Rules.jsx';
import Settings from './pages/Settings.jsx';
import { Icon } from './ui.jsx';

const PAGES = { live: ['Live', Live], rules: ['Rules', Rules], settings: ['Settings', Settings] };
const DIALOGS = { rule: RuleDialog, view: ViewDialog, parked: ParkedDialog };

async function session() {
  const res = await fetch('/api/session', { headers: authHeaders() });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

function Login({ passwordSet, onSignedIn }) {
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const submit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      setToken((await api('/api/login', 'POST', { password })).token);
      onSignedIn();
    } catch (err) { setError(err.message); }
  };
  return (
    <>
      <header><strong>UniFi View Switcher</strong></header>
      {error && <div id="banner" role="alert">{error}</div>}
      <main>
        <section>
          <h2>Sign in</h2>
          {passwordSet ? (
            <form onSubmit={submit}>
              <label>Password
                <input type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
              </label>
              <div><button className="primary">Sign in</button></div>
            </form>
          ) : (
            <div>
              <p>No password is set yet. Set one on the server, then reload this page:</p>
              <code>unifi-view-switcher -set-password && systemctl restart unifi-view-switcher</code>
            </div>
          )}
        </section>
      </main>
    </>
  );
}

function Health({ state }) {
  const [icon, tone, label] = !state.eventStream ? ['offline', 'bad', 'Protect disconnected']
    : state.engine.lastError ? ['failing', 'bad', 'Switch failing']
    : state.dryRun ? ['dryrun', 'warn', 'Dry run']
    : ['ok', 'good', 'Connected'];
  return <span className={`status ${tone}`} role="status" title={label} aria-label={label}><Icon name={icon} /></span>;
}

function Main({ onSignOut }) {
  const [data, setData] = useState(null); // { doc, state, cameras }
  const [tab, setTab] = useState('live');
  const [message, setMessage] = useState('');
  const [cameraError, setCameraError] = useState('');
  const [dialog, setDialog] = useState(null);
  const cameras = useRef([]);

  // Reads everything again. Pages never do this just by being opened.
  const reload = useCallback(async () => {
    const doc = await api('/api/config');
    const state = await api('/api/state');
    try {
      const list = await api('/api/cameras');
      cameras.current = list.sort((a, b) => a.name.localeCompare(b.name));
      setCameraError('');
    } catch (e) {
      if (!cameras.current.length) setCameraError(`Cannot list cameras: ${e.message}`);
    }
    setData({ doc, state, cameras: cameras.current });
  }, []);

  // Runs an action, showing its failure in the banner.
  const run = useCallback(async (action) => {
    try { setMessage(''); await action(); } catch (e) { setMessage(e.message); }
  }, []);

  useEffect(() => { run(reload); }, [run, reload]);

  // Saves a changed copy of the configuration. A dialog passes the document it
  // was opened with, so that a change made elsewhere is reported as a conflict
  // instead of shifting what gets edited.
  const save = useCallback(async (change, base) => {
    const next = structuredClone(base || data.doc);
    change(next.config);
    pruneViews(next.config);
    try { await api('/api/config', 'PUT', next); } finally { await reload(); }
  }, [data, reload]);

  const ready = data !== null;
  const latest = useRef();
  latest.current = { data, dialog };
  useEffect(() => {
    if (!ready) return undefined;
    let timer;
    let live = true;
    const poll = async () => {
      try {
        const state = await api('/api/state');
        if (!live) return;
        // Changed elsewhere: read it again, but not under an open dialog.
        if (state.revision !== latest.current.data.doc.revision && !latest.current.dialog) await reload();
        else setData((d) => ({ ...d, state }));
      } catch (e) {
        if (live) setMessage(e.message);
      }
      if (live) timer = setTimeout(poll, 2000);
    };
    timer = setTimeout(poll, 2000);
    return () => { live = false; clearTimeout(timer); };
  }, [ready, reload]);

  const banner = message || cameraError;
  const Page = PAGES[tab][1];
  const OpenDialog = dialog && DIALOGS[dialog.type];
  const context = data && {
    ...data,
    config: data.doc.config,
    save, reload, run, setMessage, onSignOut,
    openDialog: (type, props) => setDialog({ type, props, base: data.doc }),
  };

  return (
    <>
      <header>
        <strong>UniFi View Switcher</strong>
        <nav>
          {Object.entries(PAGES).map(([id, [label]]) => (
            <button key={id} aria-current={id === tab ? 'page' : undefined}
              onClick={() => { if (id !== tab) { setMessage(''); setTab(id); } }}>{label}</button>
          ))}
        </nav>
        {data && <Health state={data.state} />}
      </header>
      {banner && <div id="banner" role="alert">{banner}</div>}
      <main className={tab === 'live' ? 'wide' : ''}>
        {context && (
          <AppContext.Provider value={context}>
            <Page />
            {OpenDialog && <OpenDialog {...dialog.props} base={dialog.base} onClose={() => setDialog(null)} />}
          </AppContext.Provider>
        )}
      </main>
    </>
  );
}

export default function App() {
  const [auth, setAuth] = useState(null); // { signedIn, passwordSet }
  const [failure, setFailure] = useState('');
  const retry = useRef(null);
  const check = useCallback(async () => {
    clearTimeout(retry.current);
    try {
      const s = await session();
      if (!s.signedIn) clearToken();
      setAuth(s);
      setFailure('');
    } catch (e) {
      // The server may be restarting: say so and try again.
      setFailure(`Cannot reach the server: ${e.message}`);
      retry.current = setTimeout(check, 3000);
    }
  }, []);
  useEffect(() => {
    whenRejected(check);
    check();
  }, [check]);

  if (!auth) return failure ? <div id="banner" role="alert">{failure}</div> : null;
  if (!auth.signedIn) return <Login passwordSet={auth.passwordSet} onSignedIn={check} />;
  return <Main onSignOut={() => { clearToken(); check(); }} />;
}
