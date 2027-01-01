import { useState } from 'react';
import { useApp } from '../context.js';
import { cameraName, targetsOf } from '../model.js';
import { FormDialog } from '../ui.jsx';

export default function ViewDialog({ index, base, onClose }) {
  const { cameras, save } = useApp();
  const t = index == null ? { name: '', cameras: [] } : targetsOf(base.config)[index];
  const [name, setName] = useState(t.name);
  const [picked, setPicked] = useState(() => t.cameras.map((ref) => cameraName(cameras, ref)));
  const offered = [...new Set([...cameras.map((c) => c.name), ...picked])];
  // Keeps the order in which cameras were picked: it is their order on screen.
  const toggle = (camera, on) => setPicked((old) => (on ? [...old, camera] : old.filter((c) => c !== camera)));

  const store = () => save((c) => {
    const view = { name: name.trim(), cameras: picked };
    if (picked.length < 2) throw new Error('Pick two or more cameras: a single camera needs no view');
    c.target = targetsOf(c);
    if (index == null && c.target.some((x) => x.name === view.name)) throw new Error('That name is taken');
    if (index == null) c.target.push(view); else c.target[index] = view;
  }, base);

  return (
    <FormDialog title={index == null ? 'New view' : 'Edit view'} onClose={onClose} onSave={store}>
      <label>Name<input required disabled={index != null} value={name} onChange={(e) => setName(e.target.value)} /></label>
      <div>
        {offered.map((n) => (
          <label key={n} className="check"><input type="checkbox" checked={picked.includes(n)} onChange={(e) => toggle(n, e.target.checked)} />{n}</label>
        ))}
      </div>
    </FormDialog>
  );
}
