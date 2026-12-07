import fast from "./fast";

// uss branch: only the JavaScript proof of work ships (the WebAssembly
// algorithms need a Rust toolchain and are not registered server side).
export default {
  fast: fast,
  slow: fast,
} as Record<string, any>;
