export const now = () => Math.floor(Date.now() / 1000);

export function fmtDue(ts) {
  const diff = ts - now();
  if (diff <= 0) return 'Due now';
  const m = Math.ceil(diff / 60);
  if (m < 60) return `in ${m}m`;
  const h = Math.round(diff / 3600);
  if (h < 24) return `in ${h}h`;
  const d = Math.round(diff / 86400);
  if (d < 30) return `in ${d}d`;
  return new Date(ts * 1000).toLocaleDateString();
}
