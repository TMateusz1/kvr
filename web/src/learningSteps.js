// Local learning-step retries for the scheduled queue. Again and Hard re-queue
// the same side after two other cards; Good and Easy retire it. No scheduling.
export function queueRetry(queue, pos, rating) {
  if (rating > 2) return queue;
  const { id, reverse } = queue[pos];
  const opposite = (e) => e !== undefined && e.id === id && e.reverse !== reverse;
  let at = Math.min(pos + 3, queue.length);
  // Leave a gap after the inverse prompt when another card is available.
  while (at < queue.length && (opposite(queue[at]) || opposite(queue[at - 1]))) at += 1;
  queue.splice(at, 0, { id, reverse, retry: true });
  return queue;
}
