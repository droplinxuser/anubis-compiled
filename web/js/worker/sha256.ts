import { hasLeadingZeros, nonceHasher, toHex } from "@lib/sha256";
import { WorkerArgs } from "@lib/worker";

addEventListener("message", ({ data: args }: { data: WorkerArgs }) => {
  const { data, difficulty, threads } = args;
  const hash = nonceHasher(new TextEncoder().encode(data));
  const isMainThread = args.nonce === 0;
  let iterations = 0;

  // Each worker walks its own lane: nonce, nonce + threads, ...
  for (let nonce = args.nonce; ; nonce += threads) {
    const digest = hash(nonce);
    if (hasLeadingZeros(digest, difficulty)) {
      postMessage({ hash: toHex(digest), data, difficulty, nonce });
      return;
    }
    // A progress update from the first worker, every 8192 tries.
    if (isMainThread && (++iterations & 8191) === 0) {
      postMessage(nonce);
    }
  }
});
