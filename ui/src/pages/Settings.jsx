import { useEffect, useState } from 'react';
import { api } from '../api.js';
import { useApp } from '../context.js';

// Form state that starts from the saved values.
function useFields(initial) {
  const [values, setValues] = useState(initial);
  const bind = (name) => ({ value: values[name], onChange: (e) => setValues((v) => ({ ...v, [name]: e.target.value })) });
  return [values, setValues, bind];
}

function Switching() {
  const { config, save, run } = useApp();
  const sw = config.switch;
  const [f, setF, bind] = useFields({ viewer: sw.viewer, method: sw.method, view_name: sw.view_name, hold: sw.hold_seconds, window: sw.priority_window_seconds, dry: sw.dry_run });
  const [viewers, setViewers] = useState([]);
  useEffect(() => { api('/api/viewers').then(setViewers, () => {}); }, []);
  const names = [...new Set([...viewers.map((v) => v.name), f.viewer].filter(Boolean))];
  const submit = (e) => {
    e.preventDefault();
    run(() => save((c) => {
      Object.assign(c.switch, { viewer: f.viewer, method: f.method, view_name: f.view_name.trim(),
        hold_seconds: Number(f.hold), priority_window_seconds: Number(f.window), dry_run: f.dry });
    }));
  };
  return (
    <section>
      <h2>Switching</h2>
      <form onSubmit={submit}>
        <div className="grid">
          <label>Viewer
            <select {...bind('viewer')}><option value="">(none)</option>{names.map((v) => <option key={v}>{v}</option>)}</select>
          </label>
          <label>Method
            <select {...bind('method')}>
              <option value="viewer">Point the viewer at a prepared view</option>
              <option value="slots">Rewrite the cameras of one view</option>
            </select>
          </label>
          <label>Live view name (or prefix)<input required {...bind('view_name')} /></label>
          <label>Default seconds<input type="number" min="1" step="1" required {...bind('hold')} /></label>
          <label>Priority window, seconds<input type="number" min="0" step="0.5" required {...bind('window')} /></label>
        </div>
        <label className="check">
          <input type="checkbox" checked={f.dry} onChange={(e) => setF((v) => ({ ...v, dry: e.target.checked }))} />
          Dry run: log only, never change the screen
        </label>
        <div><button className="primary">Save</button></div>
      </form>
    </section>
  );
}

function Console({ hasKey }) {
  const { config, reload, run, setMessage } = useApp();
  const [f, setF, bind] = useFields({ host: config.unifi.host, key: '', pin: config.unifi.tls_fingerprint, password: '' });
  const submit = (e) => {
    e.preventDefault();
    run(async () => {
      const host = f.host.trim();
      const pin = f.pin.trim();
      if (host === config.unifi.host && !f.key && pin === config.unifi.tls_fingerprint) return;
      await api('/api/secrets', 'PUT', { password: f.password, host, api_key: f.key, tls_fingerprint: pin });
      setF((v) => ({ ...v, key: '', password: '' }));
      await reload();
      setMessage('Console settings saved.');
    });
  };
  return (
    <section>
      <h2>Console</h2>
      <form onSubmit={submit}>
        <label>Address<input required {...bind('host')} /></label>
        <label>API key<input type="password" autoComplete="off" placeholder={hasKey ? 'unchanged' : ''} {...bind('key')} /></label>
        <label>Certificate SHA-256 (empty: not checked)<input {...bind('pin')} /></label>
        <label>Your UI password (needed to change anything here)<input type="password" autoComplete="current-password" {...bind('password')} /></label>
        <div><button className="primary">Save</button></div>
      </form>
    </section>
  );
}

function Token({ label, value, field, onReplaced }) {
  const { reload, run } = useApp();
  const [visible, setVisible] = useState(false);
  const replace = () => run(async () => {
    if (!confirm('Replace this token? Senders using the old one will be refused.')) return;
    await api('/api/secrets', 'PUT', { [field]: true });
    await reload();
    await onReplaced();
  });
  return (
    <div className="item">
      <label className="grow">{label}<input type={visible ? 'text' : 'password'} readOnly value={value || ''} /></label>
      <button type="button" onClick={() => setVisible(!visible)}>Show / hide</button>
      <button type="button" onClick={replace}>{value ? 'Replace' : 'Create'}</button>
    </div>
  );
}

function Password() {
  const { run, setMessage, onSignOut } = useApp();
  const [f, setF, bind] = useFields({ current: '', next: '' });
  const submit = (e) => {
    e.preventDefault();
    run(async () => {
      await api('/api/password', 'PUT', { current: f.current, new: f.next });
      setF({ current: '', next: '' });
      setMessage('Password changed.');
    });
  };
  return (
    <section>
      <h2>Password</h2>
      <form onSubmit={submit}>
        <label>Current<input type="password" autoComplete="current-password" required {...bind('current')} /></label>
        <label>New (8 characters or more)<input type="password" autoComplete="new-password" minLength={8} required {...bind('next')} /></label>
        <div><button className="primary">Save</button></div>
      </form>
      <div className="row"><button onClick={onSignOut}>Sign out</button></div>
    </section>
  );
}

export default function Settings() {
  const { doc, run } = useApp();
  const [secrets, setSecrets] = useState(null);
  const load = async () => setSecrets(await api('/api/secrets'));
  useEffect(() => { run(load); }, []); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <>
      {/* Keyed by revision, so that a change made elsewhere shows up. */}
      <Switching key={`switching ${doc.revision}`} />
      <Console key={`console ${doc.revision}`} hasKey={secrets?.has_api_key} />
      <section>
        <h2>Webhook tokens</h2>
        <p className="muted">Send to {location.origin}/event?trigger=NAME with the header “Authorization: Bearer TOKEN”.</p>
        {/* Not before they are read: "Create" would replace a live token. */}
        {secrets && (
          <>
            <Token label="Bearer token" value={secrets.webhook_token} field="new_webhook_token" onReplaced={load} />
            <Token label="URL token, for senders that cannot set headers" value={secrets.url_token} field="new_url_token" onReplaced={load} />
          </>
        )}
      </section>
      <Password />
    </>
  );
}
