import { useState } from 'react';
import { useApp } from '../context.js';
import { choiceFor, resolveView, targetsOf } from '../model.js';
import { Dialog, Shot } from '../ui.jsx';

// Lists every camera, and any view made of several, to park on.
export default function ParkedDialog({ base, onClose }) {
  const { cameras, save } = useApp();
  const [error, setError] = useState('');
  const current = base.config.switch.park;
  const choose = async (choice, close) => {
    try {
      await save((c) => { c.switch.park = resolveView(c, choice); }, base);
      close();
    } catch (e) { setError(e.message); }
  };
  const tiles = [
    ...cameras.map((c) => ({ key: c.id, label: c.name, refs: [c.id], choice: choiceFor(base.config, cameras, c) })),
    ...targetsOf(base.config).filter((t) => t.cameras.length > 1).map((t) => ({ key: `view ${t.name}`, label: t.name, refs: t.cameras, choice: `t:${t.name}` })),
  ];
  return (
    <Dialog wide onClose={onClose}>
      {(close) => (
        <>
          <h2>Parked view</h2>
          <p className="bad">{error}</p>
          <div className="grid">
            {tiles.map((tile) => {
              const selected = tile.choice === `t:${current}`;
              return (
                <div key={tile.key} className="tile">
                  <div className="shots">{tile.refs.map((ref) => <Shot key={ref} camera={ref} />)}</div>
                  <strong>{tile.label}</strong>
                  <div>
                    <button type="button" className={selected ? 'primary' : ''} disabled={selected} onClick={() => choose(tile.choice, close)}>
                      {selected ? 'Parked here' : 'Park here'}
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
          <div className="row end"><button type="button" onClick={close}>Cancel</button></div>
        </>
      )}
    </Dialog>
  );
}
