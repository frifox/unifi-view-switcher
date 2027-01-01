// Camera snapshots need the sign-in header, so they are fetched and shown as
// blobs: one fetch per camera per period, shared by everything showing it.
import { useEffect, useState } from 'react';
import { authHeaders, rejected } from './api.js';

const PERIOD = 15000;
const PLACEHOLDER = '/placeholder.svg';
const pending = new Map(); // camera ID -> { slot, url: Promise }
const latest = new Map(); // camera ID -> URL of the last picture that arrived

const currentSlot = () => Math.floor(Date.now() / PERIOD);

function picture(id, slot) {
  const old = pending.get(id);
  if (old?.slot === slot) return old.url;
  const url = (async () => {
    const res = await fetch(`/api/cameras/${encodeURIComponent(id)}/snapshot`, { headers: authHeaders() });
    if (res.status === 401) rejected();
    if (!res.ok) throw new Error('no picture');
    return URL.createObjectURL(await res.blob());
  })();
  pending.set(id, { slot, url });
  // The previous picture is freed only once a newer one exists, and later, so
  // that everything showing it has moved on.
  url.then((next) => {
    const prev = latest.get(id);
    latest.set(id, next);
    if (prev) setTimeout(() => URL.revokeObjectURL(prev), 30000);
  }, () => {});
  return url;
}

// Starts with the last picture or the placeholder, so nothing jumps, and keeps
// the previous one when a fetch fails.
export function usePicture(id, refresh) {
  const [slot, setSlot] = useState(currentSlot);
  const [shown, setShown] = useState({ id, url: latest.get(id) });
  useEffect(() => {
    if (!refresh) return undefined;
    const timer = setInterval(() => setSlot(currentSlot()), 1000);
    return () => clearInterval(timer);
  }, [refresh]);
  useEffect(() => {
    let live = true;
    picture(id, slot).then((url) => { if (live) setShown({ id, url }); }, () => {});
    return () => { live = false; };
  }, [id, slot]);
  return (shown.id === id && shown.url) || latest.get(id) || PLACEHOLDER;
}
