import { useEffect, useRef, useState } from 'react';
import { api } from '../api.js';
import { useApp } from '../context.js';
import { cameraName, findTarget, isAppView, removeView, rulesOf, sortByAccess, targetsOf, viewUsers } from '../model.js';
import { IconButton, Thumb } from '../ui.jsx';

const CardHeader = ({ title, label, onClick }) => (
  <div className="head"><h2>{title}</h2><button type="button" className="primary" onClick={onClick}>{label}</button></div>
);

function useTest() {
  const { run } = useApp();
  return (target) => run(() => api('/api/test', 'POST', { target }));
}

function ParkedView() {
  const { config, openDialog } = useApp();
  return (
    <section>
      <h2>Parked view</h2>
      <div className="parked">
        <div>{(findTarget(config, config.switch.park)?.cameras || []).map((c) => <Thumb key={c} camera={c} />)}</div>
        <IconButton icon="edit" label="Change parked view" onClick={() => openDialog('parked')} />
      </div>
      <div className="muted">Shown when nothing is happening</div>
    </section>
  );
}

// Rules are in priority order. Dragging a handle, or pressing the arrow keys on
// it, moves the rule. Returns the order to draw and the handle's events.
function useReorder() {
  const { doc, config, save, run } = useApp();
  const rules = rulesOf(config);
  const identity = rules.map((_, i) => i);
  // While dragging or saving. It applies only to the document it was made
  // from: the saved one already has the new order.
  const [moving, setMoving] = useState(null); // { doc, order, name }
  const body = useRef(null);
  const cleanup = useRef(() => {});
  useEffect(() => () => cleanup.current(), []);
  const order = moving?.doc === doc ? moving.order : identity;

  const commit = (next, base) => {
    if (next.every((from, to) => from === to)) { setMoving(null); return; }
    run(() => save((c) => { c.rule = next.map((i) => base.config.rule[i]); }, base))
      .finally(() => setMoving(null));
  };
  const move = (list, index, to) => {
    const next = list.filter((i) => i !== index);
    next.splice(to, 0, index);
    return next;
  };

  const handlers = (index) => ({
    onKeyDown: (e) => {
      const step = { ArrowUp: -1, ArrowDown: 1 }[e.key];
      if (!step) return;
      e.preventDefault();
      const to = order.indexOf(index) + step;
      if (to < 0 || to >= order.length) return;
      const next = move(order, index, to);
      setMoving({ doc, order: next, name: null });
      commit(next, doc);
    },
    onPointerDown: (e) => {
      if (e.button !== 0) return;
      e.preventDefault();
      const base = doc;
      const name = rules[index].name;
      let current = order;
      setMoving({ doc: base, order: current, name });
      const drag = (ev) => {
        const rows = [...body.current.children];
        const dragged = rows[current.indexOf(index)];
        // The new place is the number of other rows whose middle is above.
        const to = rows.filter((row) => row !== dragged && row.getBoundingClientRect().top + row.offsetHeight / 2 < ev.clientY).length;
        if (to !== current.indexOf(index)) {
          current = move(current, index, to);
          setMoving({ doc: base, order: current, name });
        }
      };
      const end = (ev) => {
        cleanup.current();
        if (ev.type === 'pointerup') commit(current, base);
        else setMoving(null);
      };
      cleanup.current = () => {
        removeEventListener('pointermove', drag);
        removeEventListener('pointerup', end);
        removeEventListener('pointercancel', end);
      };
      addEventListener('pointermove', drag);
      addEventListener('pointerup', end);
      addEventListener('pointercancel', end);
    },
  });

  return { order, body, dragging: moving?.doc === doc ? moving.name : null, handlers };
}

function RulesTable() {
  const { config, save, run, openDialog } = useApp();
  const { order, body, dragging, handlers } = useReorder();
  const test = useTest();
  const rules = rulesOf(config);
  return (
    <div className="scroll">
      <table className="rules">
        <thead><tr><th /><th>Camera</th><th>Detects</th><th>View</th><th>Hold</th><th /></tr></thead>
        <tbody ref={body}>
          {order.map((i) => {
            const r = rules[i];
            return (
              <tr key={r.name} title={r.name} className={[r.disabled && 'off', dragging === r.name && 'dragging'].filter(Boolean).join(' ')}>
                <td><IconButton icon="grip" className="handle" label={`Move ${r.name}: drag, or use the arrow keys`} title="Drag to set priority" {...handlers(i)} /></td>
                <td>{r.webhook ? <div>Webhook<div className="muted">{r.webhook}</div></div> : <Thumb camera={r.camera} />}</td>
                <td>{r.webhook ? <span className="muted">on call</span> : r.types.join(', ')}</td>
                <td>
                  {(findTarget(config, r.target)?.cameras || []).map((c) => <Thumb key={c} camera={c} />)}
                  {r.target === config.switch.park && <div className="muted">parked view: only ends a hold</div>}
                </td>
                <td>{r.hold_seconds || config.switch.hold_seconds} s</td>
                <td>
                  <div className="group" role="group">
                    <IconButton icon="test" label="Test" onClick={() => test(r.target)} />
                    <IconButton icon={r.disabled ? 'enable' : 'disable'} label={r.disabled ? 'Enable' : 'Disable'}
                      onClick={() => run(() => save((c) => { c.rule[i].disabled = !r.disabled; }))} />
                    <IconButton icon="edit" label="Edit" onClick={() => openDialog('rule', { index: i })} />
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

// Every live view on the console, whoever made it. Read when the page opens and
// again after a change here; the server caches it.
function useLiveViews() {
  const { doc, setMessage } = useApp();
  const [views, setViews] = useState([]);
  useEffect(() => {
    let live = true;
    api('/api/liveviews').then((list) => { if (live) setViews(list); }, (e) => { if (live) setMessage(`Cannot list views: ${e.message}`); });
    return () => { live = false; };
  }, [doc.revision, setMessage]);
  return views;
}

const ViewCameras = ({ cameras }) => <div className="views-cameras">{cameras.map((c) => <Thumb key={c} camera={c} />)}</div>;

function Views() {
  const { config, cameras, save, run, openDialog } = useApp();
  const test = useTest();
  const liveViews = useLiveViews();
  const remove = (t) => run(async () => {
    const users = viewUsers(config, t.name);
    const warning = users.length ? `\n\nThis changes ${users.join(', ')} to show only ${cameraName(cameras, t.cameras[0])}.` : '';
    if (!confirm(`Delete the view “${t.name}”?${warning}`)) return;
    await save((c) => removeView(c, cameras, t.name));
  });
  return (
    <section>
      <CardHeader title="Views" label="New view" onClick={() => openDialog('view', {})} />
      <div className="scroll">
        <table className="rules">
          <thead><tr><th>Name</th><th>Cameras</th><th>Source</th><th /></tr></thead>
          <tbody>
            {targetsOf(config).map((t, i) => t.cameras.length > 1 && (
              <tr key={`app ${t.name}`}>
                <td>{t.name}</td>
                <td><ViewCameras cameras={t.cameras} /></td>
                <td>This app</td>
                <td>
                  <div className="group" role="group">
                    <IconButton icon="test" label="Show" onClick={() => test(t.name)} />
                    <IconButton icon="edit" label="Edit" onClick={() => openDialog('view', { index: i })} />
                    <IconButton icon="delete" label="Delete" onClick={() => remove(t)} />
                  </div>
                </td>
              </tr>
            ))}
            {sortByAccess(config, liveViews).map((v) => (
              <tr key={v.id} className={v.foreign ? 'foreign' : ''} title={v.foreign ? 'Belongs to another user: the app cannot change it' : undefined}>
                <td>{v.name}{v.viewers.length > 0 && <div className="good">on {v.viewers.join(', ')}</div>}</td>
                <td><ViewCameras cameras={v.cameras} /></td>
                <td>
                  Protect{v.owner && <div className="muted">owner: {v.owner}</div>}
                  {isAppView(config, v.name) && <div className="good">switched by this app</div>}
                </td>
                <td />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

export default function Rules() {
  const { openDialog } = useApp();
  return (
    <>
      <ParkedView />
      <section>
        <CardHeader title="Rules" label="New rule" onClick={() => openDialog('rule', {})} />
        <RulesTable />
      </section>
      <Views />
    </>
  );
}
