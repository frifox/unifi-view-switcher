// Small building blocks shared by the pages.
import { useEffect, useId, useRef, useState } from 'react';
import { useApp } from './context.js';
import { cameraName, findCamera } from './model.js';
import { usePicture } from './pictures.js';

// Line drawings on a 24 by 24 grid.
const ICONS = {
  test: 'M13 3L4 14h7l-1 7 9-11h-7z',
  disable: 'M9 5v14 M15 5v14',
  enable: 'M7 4l13 8-13 8z',
  edit: 'M4 20h4L19.5 8.5a2.1 2.1 0 0 0-4-4L4 16z M13.5 6.5l4 4',
  delete: 'M4 7h16 M9 7V4h6v3 M6 7l1 13h10l1-13 M10 11v5 M14 11v5',
  grip: 'M9 6h.01 M15 6h.01 M9 12h.01 M15 12h.01 M9 18h.01 M15 18h.01',
  ok: 'M20 6L9 17l-5-5',
  more: 'M12 5h.01 M12 12h.01 M12 19h.01',
  dryrun: 'M9 3h6 M10 3v6L4.5 19a1.3 1.3 0 0 0 1.2 2h12.6a1.3 1.3 0 0 0 1.2-2L14 9V3',
  failing: 'M12 3L2 20h20z M12 10v4 M12 17v.5',
  offline: 'M3 3l18 18 M8.5 5.5A9 9 0 0 1 21 12 M3 12a9 9 0 0 1 2.6-6.3 M18.4 18.4A9 9 0 0 1 5.6 18.4',
};

export const Icon = ({ name }) => <svg viewBox="0 0 24 24" aria-hidden="true"><path d={ICONS[name]} /></svg>;

export const IconButton = ({ icon, label, ...props }) => (
  <button type="button" title={label} aria-label={label} {...props}><Icon name={icon} /></button>
);

// A three-dot button with a drop-down. The popover sits above everything, so a
// scrolling sidebar does not clip it, and a click elsewhere or Escape closes it.
export function Menu({ label, items }) {
  const id = useId();
  const menu = useRef(null);
  const place = (e) => {
    const box = e.currentTarget.getBoundingClientRect();
    menu.current.style.top = `${box.bottom + 4}px`;
    menu.current.style.right = `${document.documentElement.clientWidth - box.right}px`;
  };
  return (
    <>
      <IconButton icon="more" label={label} className="kebab" popoverTarget={id} onClick={place} />
      <div ref={menu} id={id} popover="auto" className="menu">
        {items.map((item) => (
          <button key={item.label} type="button" onClick={() => { menu.current.hidePopover(); item.onClick(); }}>{item.label}</button>
        ))}
      </div>
    </>
  );
}

function Picture({ camera, thumb, refresh }) {
  const src = usePicture(camera.id, refresh);
  return <img className={thumb ? 'shot thumb' : 'shot'} alt={camera.name} width="320" height="180" src={src} />;
}

// refresh: fetch a new picture periodically, which only the Live page does.
export function Shot({ camera, thumb, refresh }) {
  const { cameras } = useApp();
  const found = findCamera(cameras, camera);
  return found ? <Picture camera={found} thumb={thumb} refresh={refresh} /> : <div className="muted">{camera} (not found)</div>;
}

// A camera name with its picture.
export function Thumb({ camera }) {
  const { cameras } = useApp();
  return <div className="cam"><Shot camera={camera} thumb /><span>{cameraName(cameras, camera)}</span></div>;
}

// A modal dialog. Cancel, Escape and a click on the backdrop close it. Closing
// goes through the element, which returns focus to where it came from; children
// get that close function.
export function Dialog({ wide, onClose, children }) {
  const ref = useRef(null);
  const close = () => {
    ref.current.close();
    onClose(); // now, not when the close event gets around to it
  };
  const pressedOutside = useRef(false);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog.open) dialog.showModal();
  }, []);
  // The press must start outside too, so that selecting text and releasing on
  // the backdrop does not discard edits.
  const outside = (e) => {
    const box = ref.current.getBoundingClientRect();
    return e.target === ref.current && (e.clientX < box.left || e.clientX > box.right || e.clientY < box.top || e.clientY > box.bottom);
  };
  return (
    <dialog ref={ref} className={wide ? 'wide' : ''} onClose={onClose}
      onPointerDown={(e) => { pressedOutside.current = outside(e); }}
      onClick={(e) => { if (pressedOutside.current && outside(e)) close(); }}>
      {children(close)}
    </dialog>
  );
}

// A dialog with a form: Save, Cancel and optionally Delete. Errors stay in it.
export function FormDialog({ title, onClose, onSave, onDelete, children }) {
  const [error, setError] = useState('');
  const run = async (fn, close) => {
    try { await fn(); close(); } catch (e) { setError(e.message); }
  };
  return (
    <Dialog onClose={onClose}>
      {(close) => (
        <form onSubmit={(e) => { e.preventDefault(); run(onSave, close); }}>
          <h2>{title}</h2>
          {children}
          <p className="bad">{error}</p>
          <div className="row">
            <button className="primary">Save</button>
            <button type="button" onClick={close}>Cancel</button>
            {onDelete && <button type="button" className="danger" onClick={() => confirm('Delete this?') && run(onDelete, close)}>Delete</button>}
          </div>
        </form>
      )}
    </Dialog>
  );
}
