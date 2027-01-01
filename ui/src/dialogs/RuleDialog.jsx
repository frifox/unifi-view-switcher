import { useState } from 'react';
import { useApp } from '../context.js';
import { choiceFor, findCamera, resolveView, rulesOf, targetsOf } from '../model.js';
import { FormDialog } from '../ui.jsx';

export default function RuleDialog({ index, seed = {}, base, onClose }) {
  const { cameras, save } = useApp();
  const config = base.config;
  const r = index == null ? { name: '', camera: '', webhook: '', types: ['person'], ...seed } : rulesOf(config)[index];
  const known = findCamera(cameras, r.camera);

  const [name, setName] = useState(r.name);
  const [kind, setKind] = useState(r.webhook ? 'webhook' : 'camera');
  const [camera, setCamera] = useState(known?.name || r.camera || cameras[0]?.name || '');
  const [types, setTypes] = useState(() => new Set(r.types || []));
  const [webhook, setWebhook] = useState(r.webhook || '');
  const [urlToken, setUrlToken] = useState(!!r.url_token);
  const [view, setView] = useState(() => {
    if (r.target) return `t:${r.target}`;
    if (known) return choiceFor(config, cameras, known);
    return targetsOf(config)[0] ? `t:${targetsOf(config)[0].name}` : `c:${cameras[0]?.name}`;
  });
  const [hold, setHold] = useState(r.hold_seconds || '');

  const singles = cameras.filter((c) => choiceFor(config, cameras, c).startsWith('c:'));
  const offered = [...new Set([...(findCamera(cameras, camera)?.types || []), 'motion', ...(r.types || []), ...types])];
  const toggle = (type, on) => setTypes((old) => {
    const next = new Set(old);
    if (on) next.add(type); else next.delete(type);
    return next;
  });

  const store = () => save((c) => {
    const isHook = kind === 'webhook';
    if (isHook && !webhook) throw new Error('Enter a trigger name');
    if (!isHook && !types.size) throw new Error('Pick something to detect');
    const rule = {
      name: name.trim(), target: resolveView(c, view),
      camera: isHook ? '' : camera, types: isHook ? [] : [...types],
      webhook: isHook ? webhook : '', url_token: isHook && urlToken,
      hold_seconds: Number(hold) || 0, disabled: !!r.disabled,
    };
    c.rule = rulesOf(c);
    if (index == null) c.rule.push(rule); else c.rule[index] = rule;
  }, base);

  return (
    <FormDialog title={index == null ? 'New rule' : 'Edit rule'} onClose={onClose} onSave={store}
      onDelete={index == null ? null : () => save((c) => { c.rule.splice(index, 1); }, base)}>
      <label>Name<input required value={name} onChange={(e) => setName(e.target.value)} /></label>
      <label>Trigger
        <select value={kind} onChange={(e) => setKind(e.target.value)}>
          <option value="camera">Camera detection</option>
          <option value="webhook">Webhook</option>
        </select>
      </label>
      {kind === 'camera' ? (
        <div className="grid">
          <label>Camera
            <select value={camera} onChange={(e) => setCamera(e.target.value)}>
              {cameras.map((c) => <option key={c.id}>{c.name}</option>)}
              {r.camera && !known && <option value={r.camera}>{r.camera} (not found)</option>}
            </select>
          </label>
          <div>
            <div className="muted">Detects</div>
            <div className="row">
              {offered.map((t) => (
                <label key={t} className="check"><input type="checkbox" checked={types.has(t)} onChange={(e) => toggle(t, e.target.checked)} />{t}</label>
              ))}
            </div>
          </div>
        </div>
      ) : (
        <div>
          <label>Trigger name: call /event?trigger=NAME
            <input pattern="[A-Za-z0-9._\-]+" placeholder="gate-open" value={webhook} onChange={(e) => setWebhook(e.target.value)} />
          </label>
          <label className="check"><input type="checkbox" checked={urlToken} onChange={(e) => setUrlToken(e.target.checked)} />Also accept the URL token (?token=)</label>
        </div>
      )}
      <label>Show
        <select value={view} onChange={(e) => setView(e.target.value)}>
          <optgroup label="Views">
            {targetsOf(config).map((t) => <option key={t.name} value={`t:${t.name}`}>{t.name} ({t.cameras.join(' + ')})</option>)}
          </optgroup>
          <optgroup label="Single camera">
            {singles.map((c) => <option key={c.id} value={`c:${c.name}`}>{c.name}</option>)}
          </optgroup>
        </select>
      </label>
      <label>Seconds
        <input type="number" min="0" step="1" placeholder={`default (${config.switch.hold_seconds})`} value={hold} onChange={(e) => setHold(e.target.value)} />
      </label>
    </FormDialog>
  );
}
