export function formatPrice(amount, currency = 'UZS', period = 'night') {
  const num = Number(amount || 0).toLocaleString('uz-UZ');
  const periodLabel = period === 'month' ? 'oy' : period === 'day' ? 'kun' : 'kecha';
  return `${num} ${currency} / ${periodLabel}`;
}

export function formatScore(score) {
  const val = Number(score || 0);
  if (val <= 0) return '0.0';
  return val.toFixed(1);
}

export function parseExtraData(raw) {
  if (!raw) return {};
  if (typeof raw === 'object') return raw;
  try {
    return JSON.parse(raw);
  } catch {
    return {};
  }
}
