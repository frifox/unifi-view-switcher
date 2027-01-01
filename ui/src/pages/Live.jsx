import { useApp } from '../context.js';
import { describe, findTarget } from '../model.js';
import { Menu, Shot } from '../ui.jsx';

function Now() {
  const { config, state } = useApp();
  const e = state.engine;
  const left = e.until ? Math.max(0, Math.round((new Date(e.until) - Date.now()) / 1000)) : 0;
  return (
    <section>
      <div className="now">
        <div id="shots" className="grid">
          {(findTarget(config, e.showing)?.cameras || []).map((c) => <Shot key={c} camera={c} refresh />)}
        </div>
        <div>
          <div className="muted">{e.parked ? 'Parked on' : `Showing for ${left} s`}</div>
          <div className="big">{e.showing}</div>
          <div className="muted">{describe(config, e.showing)}</div>
          {e.lastError && <p className="bad">{e.lastError}</p>}
          {state.dryRun && <p className="warn">Dry run: the screen is not changed.</p>}
        </div>
      </div>
    </section>
  );
}

function LogRow({ entry: x }) {
  const { openDialog } = useApp();
  const text = x.kind === 'detection' ? `${x.types?.join(', ')} on ${x.camera}`
    : x.kind === 'webhook' ? `webhook “${x.trigger || '(no name)'}”`
    : x.kind === 'switch' ? `screen → ${x.target}`
    : `${x.target || ''}: ${x.message}`;
  const ignored = (x.kind === 'detection' || x.kind === 'webhook') && !x.rules?.length;
  const seed = x.kind === 'webhook' ? { webhook: x.trigger } : { camera: x.camera, types: x.types };
  return (
    <tr>
      <td className="muted">{new Date(x.time).toLocaleTimeString()}</td>
      <td className={x.kind === 'error' ? 'bad' : ignored ? 'muted' : ''}>
        {text}{x.rules?.length > 0 && <span className="good"> ({x.rules.join(', ')})</span>}
      </td>
      <td>
        {ignored && (x.kind === 'detection' || x.trigger) &&
          <Menu label="More actions" items={[{ label: 'Create Rule', onClick: () => openDialog('rule', { seed }) }]} />}
      </td>
    </tr>
  );
}

export default function Live() {
  const { cameras, state } = useApp();
  return (
    <div className="live">
      <div className="stack">
        <Now />
        <section>
          <h2>Cameras</h2>
          <div className="grid">
            {cameras.map((c) => (
              <div key={c.id} className="tile">
                <Shot camera={c.id} refresh />
                <strong>{c.name}</strong>
                <div className="muted">{[c.state.toLowerCase(), ...(c.types || [])].join(' · ')}</div>
              </div>
            ))}
          </div>
        </section>
      </div>
      <aside>
        <section>
          <h2>Activity</h2>
          <table><tbody>{state.log.map((x) => <LogRow key={`${x.time} ${x.kind} ${x.camera || x.target || x.trigger}`} entry={x} />)}</tbody></table>
        </section>
      </aside>
    </div>
  );
}
