// Questions about the configuration, and changes to a draft of it.

export const targetsOf = (config) => config.target || [];
export const rulesOf = (config) => config.rule || [];
export const findCamera = (cameras, ref) => cameras.find((c) => c.id === ref || c.name === ref);
export const cameraName = (cameras, ref) => findCamera(cameras, ref)?.name || ref;
export const findTarget = (config, name) => targetsOf(config).find((t) => t.name === name);
export const describe = (config, name) => (findTarget(config, name)?.cameras || []).join(' + ') || name;

// A "choice" is an existing view (t:name), or a camera that gets a view of its
// own (c:name).
export function choiceFor(config, cameras, camera) {
  const t = targetsOf(config).find((t) => t.cameras.length === 1 && findCamera(cameras, t.cameras[0])?.id === camera.id);
  return t ? `t:${t.name}` : `c:${camera.name}`;
}

function unique(base, taken) {
  let name = base;
  for (let n = 2; taken.includes(name); n++) name = `${base} ${n}`;
  return name;
}

// Returns the view name for a choice, adding the view to the draft if needed.
export function resolveView(draft, choice) {
  const ref = choice.slice(2);
  if (choice.startsWith('t:')) return ref;
  const name = unique(ref.replace(/^\[.*?\]\s*/, '').toLowerCase(), targetsOf(draft).map((t) => t.name));
  draft.target = [...targetsOf(draft), { name, cameras: [ref] }];
  return name;
}

export function viewUsers(config, name) {
  const users = rulesOf(config).filter((r) => r.target === name).map((r) => `rule “${r.name}”`);
  if (config.switch.park === name) users.unshift('the parked view');
  return users;
}

// Deletes a view. Rules, and the parked view, that used it move to its first
// camera on its own.
export function removeView(draft, cameras, name) {
  const gone = findTarget(draft, name);
  const used = viewUsers(draft, name).length > 0;
  draft.target = targetsOf(draft).filter((t) => t.name !== name);
  if (!used) return;
  const camera = cameraName(cameras, gone.cameras[0]);
  const same = draft.target.find((t) => t.cameras.length === 1 && cameraName(cameras, t.cameras[0]) === camera);
  const next = resolveView(draft, same ? `t:${same.name}` : `c:${camera}`);
  for (const r of rulesOf(draft)) if (r.target === name) r.target = next;
  if (draft.switch.park === name) draft.switch.park = next;
}
